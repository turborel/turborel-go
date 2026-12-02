package turborel

import (
	"context"
	"database/sql"
	"strings"
	"testing"
)

// TestLiveExplain runs EXPLAIN through database/sql and natively.
//
// Verifies: [DESIGN] D2 a query of no arguments through database/sql
// runs as direct SQL, so EXPLAIN, EXPLAIN ANALYZE of a query and of a data
// change give their plan's rows, as Query gives them; EXPLAIN, direct SQL
// alone, is refused by Prepare (42000), as it would be of arguments
// [PROTOCOL
// Query 'Q'] [CLIENT Running statements].
func TestLiveExplain(t *testing.T) {
	t.Parallel()

	c := liveSchema(t, "EXPLAIN_TEST")
	mustRun(t, c, "CREATE TABLE EXPLAIN_TEST.T (K INTEGER)")
	mustRun(t, c, "INSERT INTO EXPLAIN_TEST.T VALUES (1), (2)")
	mustRun(t, c, "COMMIT")

	db, ctx := liveDB(t), context.Background()

	for _, query := range []string{
		"EXPLAIN SELECT K FROM EXPLAIN_TEST.T WHERE K > 1",
		"EXPLAIN ANALYZE SELECT K FROM EXPLAIN_TEST.T WHERE K > 1",
		"EXPLAIN ANALYZE UPDATE EXPLAIN_TEST.T SET K = K WHERE K > 1",
	} {
		plan := planOf(t, db, query)

		if o := mustRun(t, c, query); !o.IsQuery() || len(o.Rows) != len(plan) {
			t.Errorf("%s by Query gave %d rows, %d through database/sql", query, len(o.Rows), len(plan))
		}
	}

	prepared, err := db.PrepareContext(ctx, "EXPLAIN SELECT K FROM EXPLAIN_TEST.T WHERE K > ?")
	if err == nil {
		defer func() { _ = prepared.Close() }()
	}

	if assertState(t, err, "42000"); err != nil && !strings.Contains(err.Error(), "EXPLAIN") {
		t.Errorf("EXPLAIN prepared gave %v", err)
	}
}

// planOf gives the lines of the plan sql gives through database/sql.
func planOf(t *testing.T, db *sql.DB, query string) []string {
	t.Helper()

	rows, err := db.QueryContext(context.Background(), query)
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}

	defer func() {
		if err := rows.Close(); err != nil {
			t.Error(err)
		}
	}()

	var plan []string

	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}

		plan = append(plan, line)
	}

	if err := rows.Err(); err != nil || len(plan) == 0 {
		t.Errorf("%s gave %q, %v", query, plan, err)
	}

	return plan
}
