package turborel

import (
	"context"
	"testing"
)

// currentRole gives the session's current role, empty for none.
func currentRole(t *testing.T, c *Conn) string {
	t.Helper()

	v := mustRun(t, c, "VALUES CURRENT_ROLE").Rows[0][0]
	if _, null := v.(Null); null {
		return ""
	}

	return valueText(v)
}

// connectNaming connects as DR_U, naming database and role.
func connectNaming(t *testing.T, database, role string) (*Conn, error) {
	t.Helper()

	offer := DefaultOffer()
	offer.Database, offer.Role = database, role

	c, err := ConnectTo(context.Background(), liveTLS(t, 0, false), "DR_U", NewScram("p"),
		&Config{Timeouts: DefaultTimeouts(), Offer: &offer})
	if err == nil {
		c.SetAutocommit(true)
	}

	return c, err
}

// TestLiveDatabaseAndRole names a role and a database as a session
// begins.
//
// Verifies: [PROTOCOL Hello 'H'] Hello's role is set as SET ROLE would,
// over the user's default role, before Ready; one not granted refuses the
// login (0P000); a database the server does not serve refuses it before
// the user is proved (08004); Reset sets the named role again; ChangeUser
// begins with the new user's default role, ChangeUserAs naming a role
// for it, one not granted failing the connection; a default role granted
// no more is passed over, told by Notice 01T03 [PROTOCOL Reset 'W']
// [PROTOCOL ChangeUser 'U'] [PROTOCOL Opening a connection] [PROTOCOL
// Capabilities].
func TestLiveDatabaseAndRole(t *testing.T) {
	t.Parallel()

	owner := liveConnect(t, liveTLS(t, 0, false), Trust{}, nil)
	owner.SetAutocommit(true)

	for _, sql := range []string{
		"CREATE ROLE DR_CLERK", "CREATE ROLE DR_OTHER", "CREATE USER DR_U PASSWORD 'p' DEFAULT ROLE DR_CLERK",
		"GRANT DR_CLERK TO DR_U",
	} {
		mustRun(t, owner, sql)
	}

	c, err := connectNaming(t, "", "DR_CLERK")
	if err != nil || currentRole(t, c) != "DR_CLERK" {
		t.Fatalf("a role named gave %v", err)
	}

	mustRun(t, c, "SET ROLE NONE")

	if err := c.Reset(context.Background()); err != nil || currentRole(t, c) != "DR_CLERK" {
		t.Errorf("Reset gave %v", err)
	}

	_ = c.Close()

	_, err = connectNaming(t, "", "DR_OTHER")
	assertState(t, err, "0P000")

	_, err = connectNaming(t, "NOWHERE", "")
	assertState(t, err, sqlstateConnectionRejected)

	assertChangedRole(t)

	mustRun(t, owner, "REVOKE DR_CLERK FROM DR_U CASCADE")

	passed, err := connectNaming(t, "", "")
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = passed.Close() }()

	if notices := passed.TakeNotices(); len(notices) != 1 || notices[0].SQLState != sqlstateRolePassedOver {
		t.Errorf("a default role passed over told %+v", notices)
	}
}

// assertChangedRole changes a connection's user to DR_U, as DR_CLERK and
// as its default role, and as a role not granted, which fails it.
func assertChangedRole(t *testing.T) {
	t.Helper()

	ctx := context.Background()
	c := liveConnect(t, liveTLS(t, 0, false), Trust{}, nil)
	c.SetAutocommit(true)

	if err := c.ChangeUserAs(ctx, "DR_U", "DR_CLERK", NewScram("p")); err != nil || currentRole(t, c) != "DR_CLERK" {
		t.Fatalf("ChangeUserAs gave %v", err)
	}

	mustRun(t, c, "SET ROLE NONE")

	if err := c.Reset(ctx); err != nil || currentRole(t, c) != "DR_CLERK" {
		t.Errorf("Reset after ChangeUserAs gave %v", err)
	}

	if err := c.ChangeUser(ctx, "DR_U", NewScram("p")); err != nil || currentRole(t, c) != "DR_CLERK" {
		t.Errorf("ChangeUser gave %v, the default role not begun with", err)
	}

	err := c.ChangeUserAs(ctx, "DR_U", "DR_OTHER", NewScram("p"))
	if assertState(t, err, "0P000"); !c.IsLost() {
		t.Error("a role not granted kept the connection")
	}
}
