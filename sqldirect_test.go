package turborel

import (
	"context"
	"database/sql/driver"
	"errors"
	"io"
	"testing"
)

// directColumn replies a Description of one column N.
func (f *fake) directColumn() {
	f.reply(kindDescription, func(w *writer) {
		encodeColumns(w, []Column{{Named: true, Name: "N", Type: ExactType{Precision: 9}}})
	})
}

// directRows replies a batch of values, one a row.
func (f *fake) directRows(values ...Value) {
	f.reply(kindRows, func(w *writer) {
		w.u32(count32(len(values)))

		for _, v := range values {
			encodeValues(w, []Value{v})
		}
	})
}

// directQueries serves TestDirectQuery's queries in turn.
func directQueries(f *fake) {
	f.expect(kindQuery)
	f.done(true)

	f.expect(kindQuery)
	f.failure(-103, "42000")

	f.expect(kindQuery)
	f.directColumn()
	f.directRows(Locator{Locator: 1, Octets: 70000}, DecimalOf(2, 0))
	f.directRows(DecimalOf(3, 0))
	f.done(true)

	f.expect(kindQuery)
	f.directColumn()
	f.directRows(DecimalOf(1, 0))
	f.failure(-301, "22012")

	f.expect(kindQuery)
	f.directColumn()
	f.directRows(DecimalOf(1, 0))
	f.directRows(DecimalOf(2, 0))
	f.done(true)

	f.expect(kindQuery)
	f.directColumn()
	f.reply(kindPong, nil)
}

// TestDirectQuery reads queries of no arguments run by Query.
//
// Verifies: [DESIGN] D2 a query of no arguments through database/sql
// runs by Query: a statement not a query gives no rows; its failure is
// given; its rows come a batch at a time, all of them read before a row
// holding a locator is given, as the locator is read by requests of its
// own; a failure after rows ends them; Close reads past the rows left; a
// reply out of place loses the connection [PROTOCOL Query 'Q'].
func TestDirectQuery(t *testing.T) {
	t.Parallel()

	c := &sqlConn{conn: openGranted(t, nil, directQueries)}
	ctx := context.Background()

	none, err := c.QueryContext(ctx, "UPDATE", nil)
	if err != nil || !errors.Is(none.Next(nil), io.EOF) {
		t.Fatalf("a statement not a query gave %v", err)
	}

	_, err = c.QueryContext(ctx, "SELECT", nil)
	assertState(t, err, "42000")

	located, err := c.QueryContext(ctx, "SELECT", nil)
	if err != nil {
		t.Fatal(err)
	}

	r, _ := located.(*sqlRows)
	if err := r.streamed(); err != nil || r.streaming || len(r.rows) != 3 {
		t.Errorf("a locator's row gave %v, streaming %v, %d rows", err, r.streaming, len(r.rows))
	}

	assertDirectFails(t, c)
}

// assertDirectFails reads a query that fails after a row, closes one
// with rows left, and meets a reply out of place.
func assertDirectFails(t *testing.T, c *sqlConn) {
	t.Helper()

	ctx := context.Background()
	dest := make([]driver.Value, 1)

	failing, err := c.QueryContext(ctx, "SELECT", nil)
	if err != nil || failing.Next(dest) != nil {
		t.Fatalf("a failing query gave %v", err)
	}

	assertState(t, failing.Next(dest), "22012")

	left, err := c.QueryContext(ctx, "SELECT", nil)
	if err != nil || left.Next(dest) != nil || left.Close() != nil || left.Close() != nil {
		t.Fatalf("a query closed with rows left gave %v", err)
	}

	odd, err := c.QueryContext(ctx, "SELECT", nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := odd.Next(dest); err == nil || !c.conn.IsLost() || errors.Is(err, io.EOF) {
		t.Errorf("a reply out of place gave %v", err)
	}
}
