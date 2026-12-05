package turborel

import (
	"context"
	"testing"
)

// TestCursorClosedAfterTransaction closes a cursor whose transaction
// ended before its statement runs again.
//
// Verifies: [PROTOCOL Execute 'E'] a cursor left open as its transaction
// ends, by COMMIT, is closed by the driver before its statement is
// executed again, as the server still holds it (turborel#119); a Close the
// server answers 24000, the cursor already closed, is no failure; another
// failure of it is given and the statement not run; Deallocate closes
// every ended cursor of its statement first; a cursor read to its end, or
// closed, is not closed again [CLIENT Prepared statements].
func TestCursorClosedAfterTransaction(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	c := openGranted(t, []string{CapabilityCursors}, cursorEndScript(t))
	c.SetAutocommit(false)

	st, err := c.Prepare(ctx, "SELECT N FROM T")
	if err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if _, err := c.OpenCursor(ctx, st, nil, 1); err != nil {
			t.Fatal(err)
		}

		mustRun(t, c, "COMMIT")

		if _, err := c.Execute(ctx, st, nil); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := c.OpenCursor(ctx, st, nil, 1); err != nil {
		t.Fatal(err)
	}

	mustRun(t, c, "ROLLBACK")

	_, err = c.Execute(ctx, st, nil)
	assertState(t, err, "HY000")

	if _, err := c.OpenCursorNumbered(ctx, st, 3, nil, 1); err != nil {
		t.Fatal(err)
	}

	mustRun(t, c, "COMMIT")

	if err := c.Deallocate(ctx, st); err != nil {
		t.Fatal(err)
	}
}

// cursorEndScript serves TestCursorClosedAfterTransaction.
func cursorEndScript(t *testing.T) func(f *fake) {
	t.Helper()

	opened := func(f *fake) {
		f.expect(kindExecute)
		f.row()
		f.reply(kindSuspended, nil)
	}
	ended := func(f *fake) {
		f.expect(kindQuery)
		f.complete("00000", false)
	}
	ranAgain := func(f *fake) {
		f.expect(kindExecute)
		f.row()
		f.complete("00000", true)
	}

	return func(f *fake) {
		f.expect(kindPrepare)
		f.prepared()

		opened(f)
		ended(f)
		f.expect(kindClose)
		f.complete("00000", false)
		ranAgain(f)

		opened(f)
		ended(f)
		f.expect(kindClose)
		f.failure(-501, sqlstateInvalidCursorState)
		ranAgain(f)

		opened(f)
		ended(f)
		f.expect(kindClose)
		f.failure(-900, "HY000")

		opened(f)
		ended(f)
		f.expect(kindClose)
		f.complete("00000", false)
		f.expect(kindDeallocate)
		f.complete("00000", false)
	}
}
