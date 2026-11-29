package turborel

import (
	"context"
	"database/sql/driver"
	"testing"
)

// TestLiveCloseRollsBack closes connections with a transaction open.
//
// Verifies: [CLIENT Connecting] a connection closed with a transaction
// open rolls it back first, though SESSION.COMMIT_AT_END is ON, so
// another session sees none of its rows: of the native Close, and of the
// database/sql driver's connection discarded with a Tx never committed
// [DESIGN] D2 [PROTOCOL Terminate 'X']. Regression test: closing
// terminated at once, and the server committed the transaction.
func TestLiveCloseRollsBack(t *testing.T) {
	t.Parallel()

	owner := liveSchema(t, "CLOSE_TEST")
	mustRun(t, owner, "CREATE TABLE CLOSE_TEST.T (K INTEGER)")
	mustRun(t, owner, "COMMIT")

	if at, _ := owner.Setting("SESSION.COMMIT_AT_END"); at != "ON" {
		t.Fatalf("SESSION.COMMIT_AT_END is %q", at)
	}

	native := liveConnect(t, liveTLS(t, 0, false), Trust{}, nil)
	mustRun(t, native, "INSERT INTO CLOSE_TEST.T VALUES (1)")

	if !native.InTransaction() || native.Close() != nil {
		t.Fatal("the native connection's transaction or close")
	}

	assertDiscardedRollsBack(t)

	if n := mustRun(t, owner, "SELECT COUNT(*) FROM CLOSE_TEST.T").Rows[0][0]; valueText(n) != "0" {
		t.Errorf("%v rows committed by closing", n)
	}
}

// assertDiscardedRollsBack writes in a Tx through database/sql, never
// committed, and closes its connection as database/sql discards one.
func assertDiscardedRollsBack(t *testing.T) {
	t.Helper()

	ctx := context.Background()

	pooled, err := liveDB(t).Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}

	tx, err := pooled.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := tx.ExecContext(ctx, "INSERT INTO CLOSE_TEST.T VALUES (2)"); err != nil {
		t.Fatal(err)
	}

	discard := func(dc any) error {
		c, ok := dc.(driver.Conn)
		if !ok {
			return driver.ErrBadConn
		}

		return c.Close()
	}

	if err := pooled.Raw(discard); err != nil {
		t.Fatal(err)
	}

	_ = tx.Rollback()  // The connection is gone; database/sql discards it.
	_ = pooled.Close() // As it does here.
}
