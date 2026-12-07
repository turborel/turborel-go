package turborel

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// TestOrientationEncoded writes each orientation as Fetch's tail 24.
//
// Verifies: [PROTOCOL Fetch 'F'] an orientation is tag 24, a byte, 1
// PRIOR, 2 FIRST, 3 LAST, 4 ABSOLUTE and 5 RELATIVE, and of ABSOLUTE and
// RELATIVE an i64 as u64 after it; NEXT is a Fetch without tag 24
// [PROTOCOL The tail].
func TestOrientationEncoded(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		o    Orientation
		tail []byte
	}{
		"NEXT":        {Next(), nil},
		"PRIOR":       {Prior(), []byte{24, 1}},
		"FIRST":       {First(), []byte{24, 2}},
		"LAST":        {Last(), []byte{24, 3}},
		"ABSOLUTE 3":  {Absolute(3), []byte{24, 4, 3, 0, 0, 0, 0, 0, 0, 0}},
		"RELATIVE -1": {Relative(-1), []byte{24, 5, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}},
	}
	for name, c := range cases {
		var w writer

		c.o.encode(&w)

		if !bytes.Equal(w.buf, c.tail) || c.o.String() != name {
			t.Errorf("%s: %x, %s", name, w.buf, c.o)
		}
	}
}

// TestScrollableFlow opens a cursor scrollable and moves it.
//
// Verifies: [PROTOCOL Execute 'E'] granted scroll, Execute's tag 23 opens
// the cursor scrollable, its first rows sent as any cursor's; [PROTOCOL
// Fetch 'F'] each Fetch carries its orientation, tag 24, and gives the
// rows the server sends, Suspended saying the move found a row and a
// Complete of 02000 that it found none, the cursor still open; a Fetch
// the server refuses, as 42000 of a cursor not scrollable, is given and
// the connection kept [CLIENT Prepared statements].
func TestScrollableFlow(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	c := openGranted(t, []string{CapabilityScroll}, scrolledScript(t))

	st, err := c.Prepare(ctx, "SELECT N FROM T")
	if err != nil {
		t.Fatal(err)
	}

	if b, err := c.OpenScrollable(ctx, st, 0, nil, 1); err != nil || len(b.Rows) != 1 || !b.More {
		t.Fatalf("OpenScrollable gave %+v, %v", b, err)
	}

	if b, err := c.FetchScrolled(ctx, st, 0, Last(), 1); err != nil || len(b.Rows) != 1 || !b.More {
		t.Errorf("LAST gave %+v, %v", b, err)
	}

	if b, err := c.FetchScrolled(ctx, st, 0, Absolute(10), 1); err != nil || len(b.Rows) != 0 || b.More {
		t.Errorf("ABSOLUTE 10, past the last, gave %+v, %v", b, err)
	}

	_, err = c.FetchScrolled(ctx, st, 0, Prior(), 1)
	if assertState(t, err, "42000"); c.IsLost() {
		t.Error("a refused Fetch lost the connection")
	}

	if err := c.CloseCursor(ctx, st); err != nil {
		t.Error(err)
	}
}

// scrolledScript serves TestScrollableFlow: a Prepared; an Execute of
// tail 23 and a Fetch of LAST, each a row and Suspended; a Fetch of
// ABSOLUTE 10, a Complete of 02000; a Fetch of PRIOR, refused 42000; then
// the Close.
func scrolledScript(t *testing.T) func(f *fake) {
	t.Helper()

	tails := [][]byte{{tailScroll}, {24, 3}, {24, 4, 10, 0, 0, 0, 0, 0, 0, 0}, {24, 1}}

	return func(f *fake) {
		f.request()
		f.prepared()

		for i, tail := range tails {
			if _, body := f.request(); !bytes.HasSuffix(body, tail) {
				t.Errorf("request %d ends %x, not %x", i, body, tail)
			}

			switch i {
			case 0, 1:
				f.row()
				f.reply(kindSuspended, nil)
			case 2:
				f.complete("02000", true)
			default:
				f.failure(-104, "42000")
			}
		}

		f.request()
		f.complete("00000", true)
	}
}

// A pool's connection scrolls as a connection does.
var (
	_ = (*Pooled).OpenScrollable
	_ = (*Pooled).FetchScrolled
)

// TestScrollNeedsGrant refuses a scrollable cursor without scroll
// granted, before anything is sent.
//
// Verifies: [PROTOCOL Capabilities] a client never sends Execute's tag 23
// or Fetch's tag 24 without scroll granted, the request refused before it
// is sent; a Fetch that moves NEXT needs no grant [CLIENT Prepared
// statements].
func TestScrollNeedsGrant(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	c := openGranted(t, nil, func(f *fake) {
		if kind, _ := f.request(); kind != kindFetch {
			t.Errorf("the first request sent was %c", kind)
		}

		f.complete("02000", false)
	})

	st := &Statement{}
	_, err := c.OpenScrollable(ctx, st, 0, nil, 1)
	if err == nil || !strings.Contains(err.Error(), "did not grant scroll") {
		t.Errorf("OpenScrollable gave %v", err)
	}

	if _, err := c.FetchScrolled(ctx, st, 0, First(), 1); err == nil {
		t.Error("FIRST was sent without scroll")
	}

	if b, err := c.FetchScrolled(ctx, st, 0, Next(), 1); err != nil || b.More {
		t.Errorf("NEXT gave %+v, %v", b, err)
	}
}

// TestScrollCursorNumbers refuses a scrollable cursor of a number but 0
// without cursors granted, and a request the connection cannot send.
//
// Verifies: [CLIENT Prepared statements] OpenScrollable and FetchScrolled
// of a cursor other than 0 need cursors granted, refused before anything
// is sent; a lost connection fails each [PROTOCOL Capabilities].
func TestScrollCursorNumbers(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	c := openGranted(t, []string{CapabilityScroll}, func(*fake) {})
	st := &Statement{}

	_, err := c.OpenScrollable(ctx, st, 1, nil, 1)
	if err == nil || !strings.Contains(err.Error(), "did not grant cursors") {
		t.Errorf("OpenScrollable of cursor 1 gave %v", err)
	}

	_, err = c.FetchScrolled(ctx, st, 1, Last(), 1)
	if err == nil || !strings.Contains(err.Error(), "did not grant cursors") {
		t.Errorf("FetchScrolled of cursor 1 gave %v", err)
	}

	c.lost = broken("lost")

	if _, err := c.OpenScrollable(ctx, st, 0, nil, 1); err == nil {
		t.Error("a lost connection opened a cursor")
	}

	if _, err := c.FetchScrolled(ctx, st, 0, Last(), 1); err == nil {
		t.Error("a lost connection fetched")
	}
}
