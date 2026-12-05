package turborel

import (
	"context"
	"fmt"
	"testing"
)

// TestLiveScroll opens a cursor scrollable and moves it each way.
//
// Verifies: [PROTOCOL Execute 'E'] granted scroll, a query's cursor
// opened scrollable sends its first rows as any cursor's; [PROTOCOL Fetch
// 'F'] each orientation moves it before rows are sent, the row moved to
// the first given: LAST, PRIOR, FIRST, ABSOLUTE from the last, RELATIVE
// back, NEXT; a move after the last row gives none and leaves the cursor
// there and open, so PRIOR gives the last row; an orientation of a cursor
// not opened scrollable is refused, 42000, the cursor left where it was
// [CLIENT Prepared statements].
func TestLiveScroll(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	c := liveSchema(t, "SCROLL_TEST")
	mustRun(t, c, "CREATE TABLE SCROLL_TEST.N (K INTEGER)")
	mustRun(t, c, "INSERT INTO SCROLL_TEST.N VALUES (1), (2), (3), (4), (5)")

	st, err := c.Prepare(ctx, "SELECT K FROM SCROLL_TEST.N ORDER BY K")
	if err != nil {
		t.Fatal(err)
	}

	at := func(b *Batch, err error) string {
		t.Helper()

		if err != nil {
			t.Fatal(err)
		}

		if len(b.Rows) == 0 {
			return fmt.Sprint("none ", b.More)
		}

		return fmt.Sprint(b.Rows[0][0], " ", b.More)
	}

	if got := at(c.OpenScrollable(ctx, st, 0, nil, 1)); got != "1 true" {
		t.Errorf("opened at %s", got)
	}

	for _, move := range []struct {
		o    Orientation
		want string
	}{
		{Last(), "5 true"}, {Prior(), "4 true"}, {First(), "1 true"}, {Absolute(-2), "4 true"},
		{Relative(-2), "2 true"}, {Next(), "3 true"}, {Absolute(10), "none false"}, {Prior(), "5 true"},
	} {
		if got := at(c.FetchScrolled(ctx, st, 0, move.o, 1)); got != move.want {
			t.Errorf("%s gave %s, want %s", move.o, got, move.want)
		}
	}

	if err := c.CloseCursor(ctx, st); err != nil {
		t.Fatal(err)
	}

	forwardRefusesMove(t, c, st, at)
}

// forwardRefusesMove opens st's cursor forward only; a move of it is
// refused, 42000, and NEXT then gives the row after the one it was at.
func forwardRefusesMove(t *testing.T, c *Conn, st *Statement, at func(*Batch, error) string) {
	t.Helper()

	ctx := context.Background()

	if got := at(c.OpenCursor(ctx, st, nil, 1)); got != "1 true" {
		t.Errorf("a forward cursor opened at %s", got)
	}

	_, err := c.FetchScrolled(ctx, st, 0, Prior(), 1)
	assertState(t, err, "42000")

	if got := at(c.Fetch(ctx, st, 1)); got != "2 true" {
		t.Errorf("after the refused move, NEXT gave %s", got)
	}
}
