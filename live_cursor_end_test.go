package turborel

import (
	"context"
	"database/sql"
	"testing"
)

// TestLiveCursorEndsWithTransaction executes a statement again after the
// transaction its cursor was open in ended.
//
// Verifies: [PROTOCOL Execute 'E'] a transaction's end closes every
// cursor opened in it, forward or scrollable, whether COMMIT or ROLLBACK
// ends it (Turborel's RULES.md D3680): an Execute of its statement opens
// it anew, with no Close before it, through database/sql's Tx too; a
// Fetch of the cursor so closed fails, 24000, and so does a Close of it,
// given to the program as it came [CLIENT Prepared statements].
func TestLiveCursorEndsWithTransaction(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	c := liveSchema(t, "CURSOR_END")
	mustRun(t, c, "CREATE TABLE CURSOR_END.N (K INTEGER)")
	mustRun(t, c, "INSERT INTO CURSOR_END.N VALUES (1), (2), (3)")

	st, err := c.Prepare(ctx, "SELECT K FROM CURSOR_END.N ORDER BY K")
	if err != nil {
		t.Fatal(err)
	}

	c.SetAutocommit(false)

	for _, end := range []string{"COMMIT", "ROLLBACK"} {
		for _, scrollable := range []bool{false, true} {
			open := c.OpenCursor
			if scrollable {
				open = func(ctx context.Context, st *Statement, values []Value, rows uint32) (*Batch, error) {
					return c.OpenScrollable(ctx, st, 0, values, rows)
				}
			}

			if _, err := open(ctx, st, nil, 1); err != nil {
				t.Fatal(err)
			}

			mustRun(t, c, end)

			if o, err := c.Execute(ctx, st, nil); err != nil || len(o.Rows) != 3 {
				t.Errorf("%s, scrollable %v: executed again, %v", end, scrollable, err)
			}

			mustRun(t, c, "ROLLBACK")
		}
	}

	if _, err := c.OpenCursor(ctx, st, nil, 1); err != nil {
		t.Fatal(err)
	}

	mustRun(t, c, "COMMIT")

	_, err = c.Fetch(ctx, st, 1)
	assertState(t, err, "24000")
	assertState(t, c.CloseCursor(ctx, st), "24000")

	assertTxRowsEnd(t)
}

// assertTxRowsEnd reads part of a query's rows in a database/sql Tx,
// commits, and queries again by the same prepared statement.
func assertTxRowsEnd(t *testing.T) {
	t.Helper()

	ctx := context.Background()
	db := sql.OpenDB(NewDBConnector(liveSettings(t, "", "")))

	t.Cleanup(func() { _ = db.Close() })

	st, err := db.PrepareContext(ctx, "SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES")
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = st.Close() }()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}

	inTx := tx.StmtContext(ctx, st)
	defer func() { _ = inTx.Close() }()

	rows, err := inTx.QueryContext(ctx)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		t.Fatalf("the rows: %v", rows.Err())
	}

	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	again, err := st.QueryContext(ctx)
	if err != nil {
		t.Fatalf("queried again after the commit: %v", err)
	}

	defer func() { _ = again.Close() }()

	if err := again.Err(); err != nil {
		t.Error(err)
	}
}
