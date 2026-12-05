package turborel

import (
	"bytes"
	"context"
	"database/sql/driver"
	"errors"
	"io"
	"testing"
)

// TestNotRetried ends connecting at a refusal not to be retried.
//
// Verifies: [PROTOCOL A refusal not to be retried] SQLSTATE 08T01, SQLCODE
// -919, at login in place of Ready, is given whole and no next server is
// tried, and database/sql is given it wrapping no driver.ErrBadConn; in
// reply to a session's next request it is given whole, the connection
// lost, and database/sql given it without ErrBadConn after [CLIENT
// Several servers] [PROTOCOL Errors and notices].
func TestNotRetried(t *testing.T) {
	t.Parallel()

	reached := false
	next := listen(t, func(f *fake) {
		reached = true
		greeted(nil)(f)
	})

	s := localSettings(listen(t, rejected(sqlstateNotRetried)), next)
	s.TLSMode = TLSDisable

	_, err := s.Connect(context.Background())
	if assertState(t, err, sqlstateNotRetried); reached {
		t.Error("the next server was tried after 08T01")
	}

	alone := localSettings(listen(t, rejected(sqlstateNotRetried)))
	alone.TLSMode = TLSDisable

	if _, err := NewDBConnector(alone).Connect(context.Background()); errors.Is(err, driver.ErrBadConn) {
		t.Error("database/sql was given 08T01 as ErrBadConn")
	}

	c := &sqlConn{conn: openGranted(t, nil, func(f *fake) {
		f.expect(kindQuery)
		f.failure(sqlcodeConnection, sqlstateNotRetried)
	})}

	_, err = c.conn.Query(context.Background(), "VALUES 1")
	if assertState(t, err, sqlstateNotRetried); !c.conn.IsLost() || errors.Is(c.usable(), driver.ErrBadConn) {
		t.Error("08T01 of a request kept the connection, or was given as ErrBadConn")
	}
}

// refusing is a stream a server refused before Hello: writes fail, and
// reads give its one Error.
type refusing struct {
	io.Reader
}

func (refusing) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func (refusing) Close() error              { return nil }

// TestRefusedBeforeHello reads the one Error a server sends before Hello.
//
// Verifies: [PROTOCOL A refusal before Hello] a server that refuses a
// connection before Hello sends one Error with no tail, as 08004 past
// SERVER.MAX_CONNECTIONS; a client whose Hello cannot be written reads one
// frame and gives its Error; with none, the write's failure [PROTOCOL
// Opening a connection].
func TestRefusedBeforeHello(t *testing.T) {
	t.Parallel()

	refusal := encodeReply(kindError, func(w *writer) {
		w.failure(&Error{SQLCode: sqlcodeConnection, SQLState: sqlstateConnectionRejected, Message: "too many"})
	})

	_, err := Open(context.Background(), refusing{bytes.NewReader(refusal)}, "ANN", Trust{}, nil)
	if assertState(t, err, sqlstateConnectionRejected); err != nil && asError(err).Message != "too many" {
		t.Errorf("the refusal gave %v", err)
	}

	_, err = Open(context.Background(), refusing{bytes.NewReader(nil)}, "ANN", Trust{}, nil)
	assertState(t, err, sqlstateConnectionFailure)
}

// TestDefaultRolePassedOver keeps the Notice of a default role passed
// over at login.
//
// Verifies: [PROTOCOL Opening a connection] a Notice of 01T03, severity
// WARNING, before Ready says the user's default role was passed over, and
// is kept as any notice is [PROTOCOL Errors and notices].
func TestDefaultRolePassedOver(t *testing.T) {
	t.Parallel()

	c, err := openFake(t, Trust{}, fakeConfig(DefaultOffer()), func(f *fake) {
		f.expect(kindHello)
		f.reply(kindNotice, func(w *writer) {
			w.str(sqlstateRolePassedOver)
			w.str("the default role R is granted no more")
			w.u8(tailSeverity)
			w.str("WARNING")
		})
		f.ready(CapabilityNotices)
	})
	if err != nil {
		t.Fatal(err)
	}

	notices := c.TakeNotices()
	if len(notices) != 1 || notices[0].SQLState != sqlstateRolePassedOver || notices[0].Diagnostics.Severity != "WARNING" {
		t.Errorf("notices %+v", notices)
	}
}

// TestRoleRefusedFails fails the connection whose Reset or ChangeUser the
// server refuses for its role.
//
// Verifies: [PROTOCOL Reset 'W'] a Reset refused as the role named is
// granted no more (SQLSTATE 0P000) fails the connection, as the server
// closes it; a ChangeUser refused fails it too [PROTOCOL ChangeUser 'U'].
func TestRoleRefusedFails(t *testing.T) {
	t.Parallel()

	reset := openGranted(t, []string{CapabilityReset}, func(f *fake) {
		f.expect(kindReset)
		f.failure(-551, sqlstateRoleRefused)
	})

	if err := reset.Reset(context.Background()); err == nil || !reset.IsLost() {
		t.Errorf("a Reset refused for its role gave %v, the connection kept", err)
	}

	changed := openGranted(t, []string{CapabilityChangeUser}, func(f *fake) {
		f.expect(kindChangeUser)
		f.failure(-551, sqlstateRoleRefused)
	})

	err := changed.ChangeUserAs(context.Background(), "BOB", "CLERK", Trust{})
	if assertState(t, err, sqlstateRoleRefused); !changed.IsLost() {
		t.Error("a ChangeUser refused kept the connection")
	}
}

// TestCommitInDoubt gives a commit in doubt whole, never sending it again.
//
// Verifies: [PROTOCOL Errors and notices] SQLSTATE 08007, SQLCODE -922, a
// commit in doubt, is given whole to the program, through database/sql
// too, wrapping no driver.ErrBadConn there or after, so database/sql
// tries it on no other connection; no second COMMIT is sent, nor the
// transaction replayed.
func TestCommitInDoubt(t *testing.T) {
	t.Parallel()

	const sqlcodeInDoubt = -922

	after := make(chan int, 1)
	c := &sqlConn{conn: openGranted(t, nil, func(f *fake) {
		f.expect(kindQuery)
		f.failure(sqlcodeInDoubt, sqlstateCommitInDoubt)

		more := 0

		for {
			if _, _, err := readFrame(f.r, maxBody, false); err != nil {
				break
			}

			more++
		}

		after <- more
	})}

	tx, err := c.BeginTx(context.Background(), driver.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}

	err = tx.Commit()
	assertState(t, err, sqlstateCommitInDoubt)

	if errors.Is(err, driver.ErrBadConn) || asError(err).SQLCode != sqlcodeInDoubt {
		t.Errorf("the commit in doubt gave %v", err)
	}

	if err := c.usable(); errors.Is(err, driver.ErrBadConn) || asError(err).SQLState != sqlstateCommitInDoubt {
		t.Errorf("after the commit in doubt, %v", err)
	}

	_ = c.Close()

	if more := <-after; more != 0 {
		t.Errorf("%d requests were sent after the commit in doubt", more)
	}
}
