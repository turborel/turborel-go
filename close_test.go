package turborel

import (
	"context"
	"testing"
)

// closeScript serves a write in a transaction, then a ROLLBACK noted in
// sent: done and followed by Terminate, or refused, the transaction
// still open, and followed by nothing but the connection's end.
func closeScript(sent *[]string, refused bool) func(f *fake) {
	return func(f *fake) {
		f.expect(kindQuery)
		f.done(true)

		*sent = append(*sent, newReader(f.expect(kindQuery), "request").str())
		if !refused {
			f.done(false)
			f.expect(kindTerminate)

			return
		}

		f.reply(kindError, func(w *writer) {
			w.failure(&Error{SQLCode: -201, SQLState: "40000", Message: "refused", Active: true})
		})

		if kind, _, err := readFrame(f.r, maxBody, false); err == nil {
			f.t.Errorf("a refused ROLLBACK was followed by %c", kind)
		}
	}
}

// TestCloseRollsBack rolls an open transaction back before it
// terminates.
//
// Verifies: [CLIENT Connecting] Close of a connection with a transaction
// open sends ROLLBACK, then Terminate, whatever SESSION.COMMIT_AT_END
// says; a ROLLBACK refused with the transaction still open sends no
// Terminate, which would commit it, and Close gives its failure, the
// stream closed; one with no transaction open sends Terminate alone
// [PROTOCOL Terminate 'X'].
func TestCloseRollsBack(t *testing.T) {
	t.Parallel()

	for _, refused := range []bool{false, true} {
		var sent []string

		c := openGranted(t, nil, closeScript(&sent, refused))

		mustRun(t, c, "INSERT INTO T VALUES (1)")

		err := c.Close()
		if refused {
			assertState(t, err, "40000")
		} else if err != nil {
			t.Error(err)
		}

		if len(sent) != 1 || sent[0] != rollbackStatement || !c.IsLost() {
			t.Errorf("Close sent %q", sent)
		}
	}

	idle := openGranted(t, nil, func(f *fake) { f.expect(kindTerminate) })
	if err := idle.Close(); err != nil || idle.Close() != nil {
		t.Errorf("Close of no transaction gave %v", err)
	}

	if _, err := idle.Query(context.Background(), "VALUES 1"); err == nil {
		t.Error("a connection closed took a query")
	}
}
