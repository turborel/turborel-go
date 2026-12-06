package turborel

import (
	"context"
	"database/sql"
	"testing"
)

// liveStatements is more statements than a server holds on a connection,
// SERVER.MAX_STATEMENTS of 1024.
const liveStatements = 3000

// TestLiveStatementsReleased prepares far more statements on one
// connection than the server holds, each released as the program lets go
// of it.
//
// Verifies: [CLIENT Prepared statements] through database/sql, a Stmt
// prepared and closed per request, an Exec and a Query with arguments,
// their Rows closed, each release their server statement; natively, a
// statement deallocated, and one dropped unreachable without Deallocate,
// which the connection deallocates before its next Prepare: so 3000 of
// each on one connection never meet TB918, SERVER.MAX_STATEMENTS.
func TestLiveStatementsReleased(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db := sql.OpenDB(NewDBConnector(liveSettings(t, "", "")))
	db.SetMaxOpenConns(1)

	t.Cleanup(func() { _ = db.Close() })

	for i := range liveStatements {
		preparedPerRequest(t, db, i)

		var n int64

		if _, err := db.ExecContext(ctx, "VALUES CAST(? AS INTEGER)", i); err != nil {
			t.Fatalf("Exec %d: %v", i, err)
		}

		if err := db.QueryRowContext(ctx, "VALUES CAST(? AS INTEGER)", i).Scan(&n); err != nil {
			t.Fatalf("Query %d: %v", i, err)
		}
	}

	assertNativeReleased(t)
}

// preparedPerRequest prepares a statement, queries by it and closes it,
// as a program does for one request.
func preparedPerRequest(t *testing.T, db *sql.DB, i int) {
	t.Helper()

	ctx := context.Background()

	st, err := db.PrepareContext(ctx, "VALUES CAST(? AS INTEGER)")
	if err != nil {
		t.Fatalf("Stmt %d: %v", i, err)
	}

	defer func() { _ = st.Close() }()

	var n int64
	if err := st.QueryRowContext(ctx, i).Scan(&n); err != nil {
		t.Fatalf("Stmt %d: %v", i, err)
	}
}

// assertNativeReleased prepares 3000 statements natively on one
// connection, deallocating half and dropping the rest.
func assertNativeReleased(t *testing.T) {
	t.Helper()

	ctx := context.Background()
	c := liveConnect(t, liveTLS(t, 0, false), Trust{}, nil)

	for i := range liveStatements {
		st, err := c.Prepare(ctx, "VALUES 1")
		if err != nil {
			t.Fatalf("Prepare %d: %v", i, err)
		}

		if i%2 == 0 {
			if err := c.Deallocate(ctx, st); err != nil {
				t.Fatal(err)
			}
		}

		// Dropped statements are released as the collector finds them;
		// a program's own garbage collections come as it allocates.
		if i%100 == 99 && !waitDropped(c, 1) {
			t.Fatal("no statement dropped was noted")
		}
	}
}
