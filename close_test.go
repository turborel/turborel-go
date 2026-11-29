package turborel

import (
	"context"
	"testing"
)

// TestCloseRollsBack rolls an open transaction back before it
// terminates.
//
// Verifies: [CLIENT Connecting] Close of a connection with a transaction
// open sends ROLLBACK, then Terminate, whatever SESSION.COMMIT_AT_END
// says; a ROLLBACK refused still ends the session; one with no
// transaction open sends Terminate alone [PROTOCOL Terminate 'X'].
func TestCloseRollsBack(t *testing.T) {
	t.Parallel()

	for _, refused := range []bool{false, true} {
		var sent []string

		c := openGranted(t, nil, func(f *fake) {
			f.expect(kindQuery)
			f.done(true)

			sent = append(sent, newReader(f.expect(kindQuery), "request").str())
			if refused {
				f.failure(-201, "40000")
			} else {
				f.done(false)
			}

			f.expect(kindTerminate)
		})

		mustRun(t, c, "INSERT INTO T VALUES (1)")

		if err := c.Close(); err != nil || len(sent) != 1 || sent[0] != rollbackStatement {
			t.Errorf("Close gave %v, sent %q", err, sent)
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
