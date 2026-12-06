package turborel

import (
	"context"
	"encoding/binary"
	"runtime"
	"testing"
	"time"
)

// waitDropped collects garbage until the connection has noted n
// statements let go of, or a while has passed.
func waitDropped(c *Conn, n int) bool {
	for deadline := time.Now().Add(fakeWait); time.Now().Before(deadline); {
		runtime.GC()

		c.drops.mu.Lock()
		got := len(c.drops.list)
		c.drops.mu.Unlock()

		if got >= n {
			return true
		}

		time.Sleep(time.Millisecond)
	}

	return false
}

// releaseScript serves TestDroppedStatementReleased: three Prepares; the
// third's Deallocate; the first's, dropped, before a fourth Prepare; and
// a fifth Prepare with no Deallocate before it.
func releaseScript(t *testing.T) func(f *fake) {
	t.Helper()

	return func(f *fake) {
		for range 3 {
			f.expect(kindPrepare)
			f.prepared()
		}

		f.expect(kindDeallocate)
		f.complete("00000", false)

		if number := binary.LittleEndian.Uint32(f.expect(kindDeallocate)); number != 0 {
			t.Errorf("deallocated %d, not the statement dropped", number)
		}

		f.complete("00000", false)
		f.expect(kindPrepare)
		f.prepared()
		f.expect(kindPrepare)
		f.prepared()
	}
}

// TestDroppedStatementReleased deallocates a statement the program let go
// of before it prepares another.
//
// Verifies: [CLIENT Prepared statements] a statement dropped unreachable
// without Deallocate is released: the garbage collector's cleanup notes
// it, and the connection deallocates it before its next Prepare, so a
// program never reaches SERVER.MAX_STATEMENTS by ordinary use; one
// deallocated is not deallocated again, nor one of a numbering a pool's
// reset ended.
func TestDroppedStatementReleased(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	c := openGranted(t, nil, releaseScript(t))

	if _, err := c.Prepare(ctx, "SELECT N FROM T"); err != nil {
		t.Fatal(err)
	}

	kept, err := c.Prepare(ctx, "SELECT N FROM T")
	if err != nil {
		t.Fatal(err)
	}

	freed, err := c.Prepare(ctx, "SELECT N FROM T")
	if err != nil {
		t.Fatal(err)
	}

	if err := c.Deallocate(ctx, freed); err != nil {
		t.Fatal(err)
	}

	freed = nil

	if !waitDropped(c, 1) {
		t.Fatal("the statements dropped were not noted")
	}

	if _, err := c.Prepare(ctx, "SELECT N FROM T"); err != nil {
		t.Fatal(err)
	}

	runtime.KeepAlive(kept)
	kept = nil
	c.renumbered()

	if !waitDropped(c, 1) {
		t.Fatal("the statement dropped was not noted")
	}

	if _, err := c.Prepare(ctx, "SELECT N FROM T"); err != nil {
		t.Fatal(err)
	}

	_, _ = freed, kept
}
