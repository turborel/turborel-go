package turborel

import (
	"bytes"
	"context"
	"database/sql/driver"
	"errors"
	"io"
	"sync/atomic"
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
// closes it; [PROTOCOL ChangeUser 'U'] a ChangeUser refused, whatever the
// refusal's SQLSTATE, of class 28, 0P000 for a role or any other, fails
// it too, database/sql given ErrBadConn after.
func TestRoleRefusedFails(t *testing.T) {
	t.Parallel()

	reset := openGranted(t, []string{CapabilityReset}, func(f *fake) {
		f.expect(kindReset)
		f.failure(-551, sqlstateRoleRefused)
	})

	if err := reset.Reset(context.Background()); err == nil || !reset.IsLost() {
		t.Errorf("a Reset refused for its role gave %v, the connection kept", err)
	}

	for _, refusal := range []struct {
		code  int32
		state string
	}{{-551, sqlstateRoleRefused}, {sqlcodeConnection, sqlstateInvalidAuthorization}, {-104, "42000"}} {
		changed := &sqlConn{conn: openGranted(t, []string{CapabilityChangeUser}, func(f *fake) {
			f.expect(kindChangeUser)
			f.failure(refusal.code, refusal.state)
		})}

		err := changed.conn.ChangeUserAs(context.Background(), "BOB", "CLERK", Trust{})
		if assertState(t, err, refusal.state); !changed.conn.IsLost() || !errors.Is(changed.usable(), driver.ErrBadConn) {
			t.Errorf("a ChangeUser refused with %s kept the connection", refusal.state)
		}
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

// TestServerGone takes a connection whose server is gone as lost.
//
// Verifies: [PROTOCOL Errors and notices] SQLSTATE TBS01, SQLCODE -917, a
// database whose store a newer opener took, and TBR04, a member removed
// from its replica group, each serving nothing more, reads included: given
// whole, the connection lost and never used again, database/sql given
// ErrBadConn after so it takes another connection; [CLIENT Several
// servers] the settings that made it pass that server for the next host
// after, a pool's next connection among them, never connecting to it again
// on their own; a login refused so passes to the next host, and is never
// a reason to make a round of the hosts again.
func TestServerGone(t *testing.T) {
	t.Parallel()

	for _, state := range []string{sqlstateFenced, sqlstateRemoved} {
		c := &sqlConn{conn: openGranted(t, nil, func(f *fake) {
			f.expect(kindQuery)
			f.failure(sqlcodeGone, state)
		})}

		_, err := c.conn.Query(context.Background(), "VALUES 1")
		if assertState(t, err, state); !c.conn.IsLost() || !errors.Is(c.usable(), driver.ErrBadConn) {
			t.Errorf("%s kept the connection, or was not given to database/sql as ErrBadConn after", state)
		}

		assertGonePassed(t, state)
		assertGoneAtLogin(t, state)
	}
}

// assertGoneAtLogin connects past a server that refuses the login as
// gone, and tries a server alone that does so once, never again.
func assertGoneAtLogin(t *testing.T, state string) {
	t.Helper()

	next := localSettings(listen(t, rejected(state)), listen(t, greeted(nil)))
	next.TLSMode = TLSDisable

	conn, err := next.Connect(context.Background())
	if err != nil {
		t.Fatalf("the next host after %s: %v", state, err)
	}

	_ = conn.Close()

	port, made := reopeningAs(t, state, 2)
	alone := localSettings(port)
	alone.TLSMode = TLSDisable

	for range 2 {
		_, err = alone.Connect(context.Background())
		assertState(t, err, state)
	}

	if made.Load() != 1 {
		t.Errorf("a server gone, %s, was tried %d times", state, made.Load())
	}
}

// assertGonePassed connects by settings of two hosts, the first of which
// answers a statement as gone; the settings' next connection, and a pool's
// of them, go to the second, never to the first again.
func assertGonePassed(t *testing.T, state string) {
	t.Helper()

	var again atomic.Bool

	first := listen(t, func(f *fake) {
		greeted(nil)(f)
		f.expect(kindQuery)
		f.failure(sqlcodeGone, state)
	}, func(*fake) { again.Store(true) })
	s := localSettings(first, listen(t, greeted(nil), greeted(nil)))
	s.TLSMode = TLSDisable

	c, err := s.Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.Query(context.Background(), "VALUES 1")
	assertState(t, err, state)

	next, err := s.Connect(context.Background())
	if err != nil || again.Load() {
		t.Fatalf("the next connection: %v, the server gone tried again %v", err, again.Load())
	}

	_ = next.Close()

	pooled, err := NewPool(s, PoolConfig{Max: 1}).Get(context.Background())
	if err != nil || again.Load() {
		t.Fatalf("a pool's connection: %v, the server gone tried again %v", err, again.Load())
	}

	pooled.Release()
}

// TestFailuresKeepConnection gives a statement's failure whole, the
// connection kept and the transaction as the server says.
//
// Verifies: [PROTOCOL Errors and notices] class 40, the transaction rolled
// back, 40000, 40001 and 40002, leaves no transaction active; TB911, a
// conflict whose statement was undone, keeps it active; TB918, a budget
// or limit spent; TB910, TB912, TB914, TB915 and TB916; and class 25,
// 25000, 25001, 25006 and 25007, a branch of a transaction over ranges
// that would change both definitions and rows, each the transaction as
// its active flag says:
// every one given whole as the server sent it, never of class 08, the
// connection kept and not ErrBadConn to database/sql, and nothing run
// again on the driver's own.
func TestFailuresKeepConnection(t *testing.T) {
	t.Parallel()

	cases := []struct {
		state  string
		code   int32
		active bool
	}{
		{"40000", -911, false}, {"40001", -911, false}, {"40002", -911, false},
		{"TB911", -911, true}, {"TB918", -904, true},
		{"TB910", -910, true}, {"TB912", -912, true}, {"TB914", -914, false}, {"TB915", -915, true},
		{"TB916", -916, true}, {"25000", -817, true}, {"25001", -817, true}, {"25006", -817, false},
		{"25007", -817, true},
	}
	for _, k := range cases {
		sent := &Error{SQLCode: k.code, SQLState: k.state, Message: "as the server said", Active: k.active}
		requests := make(chan int, 1)
		c := &sqlConn{conn: openGranted(t, nil, func(f *fake) {
			f.expect(kindQuery)
			f.reply(kindError, func(w *writer) { w.failure(sent) })
			requests <- countRequests(f)
		})}

		_, err := c.conn.Query(context.Background(), "UPDATE T SET N = 1")

		got := asError(err)
		if got.SQLCode != k.code || got.SQLState != k.state || got.Message != sent.Message ||
			c.conn.IsLost() || c.conn.InTransaction() != k.active || c.usable() != nil {
			t.Errorf("%s gave %v, lost %v, in a transaction %v", k.state, err, c.conn.IsLost(), c.conn.InTransaction())
		}

		_ = c.conn.stream.Close() // Ended with no request, so any request counted is one the driver made.

		if n := <-requests; n != 0 {
			t.Errorf("%s: %d requests followed", k.state, n)
		}
	}
}

// countRequests reads the client's frames until its stream ends, and
// gives how many came that were not Terminate.
func countRequests(f *fake) int {
	more := 0

	for {
		kind, _, err := readFrame(f.r, maxBody, false)
		if err != nil {
			return more
		}

		if kind != kindTerminate {
			more++
		}
	}
}

// TestReadOnlyRefusalNotGone keeps a server that refuses a change with
// 25000, SQLCODE -917, as a backup does.
//
// Verifies: [CLIENT Several servers] a server is taken as gone by
// SQLSTATE TBS01 or TBR04 alone, never by SQLCODE -917, which class 25
// shares: a backup's 25000 refusal of a write keeps the connection, and
// the settings' next connection goes to that server again [PROTOCOL
// Errors and notices].
func TestReadOnlyRefusalNotGone(t *testing.T) {
	t.Parallel()

	var again atomic.Bool

	backup := listen(t, func(f *fake) {
		greeted(nil)(f)
		f.expect(kindQuery)
		f.failure(sqlcodeGone, sqlstateInvalidTransactionState)
	}, func(f *fake) {
		again.Store(true)
		greeted(nil)(f)
	})
	s := localSettings(backup, listen(t, greeted(nil)))
	s.TLSMode = TLSDisable

	c, err := s.Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.Query(context.Background(), "INSERT INTO T VALUES (1)")
	if assertState(t, err, sqlstateInvalidTransactionState); c.IsLost() {
		t.Error("25000 of SQLCODE -917 lost the connection")
	}

	next, err := s.Connect(context.Background())
	if err != nil || !again.Load() {
		t.Fatalf("the next connection: %v, the backup tried again %v", err, again.Load())
	}

	_ = next.Close()
}

// TestStorageFullAtLogin passes a server whose database waits for room.
//
// Verifies: [CLIENT Several servers] a login refused with SQLSTATE 53100,
// as the database waits for room under its STORAGE.MAX_BYTES, passes to
// the next host, and is never a reason to make the round of the hosts
// again; a server alone so refused is tried once, its failure given;
// decided by SQLSTATE 53100 at login alone, a statement's 53100 keeping
// its connection.
func TestStorageFullAtLogin(t *testing.T) {
	t.Parallel()

	const storageFull = "53100"

	next := localSettings(listen(t, rejected(storageFull)), listen(t, greeted(nil)))
	next.TLSMode = TLSDisable

	conn, err := next.Connect(context.Background())
	if err != nil {
		t.Fatalf("the next host after 53100: %v", err)
	}

	_ = conn.Close()

	port, made := reopeningAs(t, storageFull, 2)
	alone := localSettings(port)
	alone.TLSMode = TLSDisable

	_, err = alone.Connect(context.Background())
	if assertState(t, err, storageFull); made.Load() != 1 {
		t.Errorf("a server waiting for room was tried %d times", made.Load())
	}

	c := openGranted(t, nil, func(f *fake) {
		f.expect(kindQuery)
		f.failure(-904, storageFull)
	})

	_, err = c.Query(context.Background(), "INSERT INTO T VALUES (1)")
	if assertState(t, err, storageFull); c.IsLost() {
		t.Error("a statement's 53100 lost the connection")
	}
}

// TestRangeRefusalKeepsConnection gives a statement's 28T02 whole and
// keeps the connection.
//
// Verifies: [PROTOCOL Errors and notices] SQLSTATE 28T02, SQLCODE -104, a
// cluster node's certificate bound to other ranges, which a statement on
// a compute node may meet: a statement's class 28 of an SQLCODE other
// than -919 leaves the connection, as 28T02 and the 28000 of SET SESSION
// AUTHORIZATION do, while one of -919, the session's user dropped, ends it
// (Turborel's RULES.md D3720); each given whole, a connection kept not
// ErrBadConn to database/sql, and nothing run again.
func TestRangeRefusalKeepsConnection(t *testing.T) {
	t.Parallel()

	for _, k := range []struct {
		code  int32
		state string
		lost  bool
	}{
		{-104, sqlstateOtherRanges, false},
		{-104, sqlstateInvalidAuthorization, false},
		{-919, sqlstateInvalidAuthorization, true},
	} {
		sent := &Error{SQLCode: k.code, SQLState: k.state, Message: "as the server said"}
		requests := make(chan int, 1)
		c := &sqlConn{conn: openGranted(t, nil, func(f *fake) {
			f.expect(kindQuery)
			f.reply(kindError, func(w *writer) { w.failure(sent) })
			requests <- countRequests(f)
		})}

		_, err := c.conn.Query(context.Background(), "SELECT K FROM R")
		if got := asError(err); got.SQLState != k.state || got.Message != sent.Message || c.conn.IsLost() != k.lost ||
			(c.usable() == nil) == k.lost {
			t.Errorf("%s of %d gave %v, lost %v", k.state, k.code, err, c.conn.IsLost())
		}

		_ = c.conn.stream.Close() // Ended with no request, so any request counted is one the driver made.

		if n := <-requests; n != 0 {
			t.Errorf("%s of %d: %d requests followed", k.state, k.code, n)
		}
	}
}
