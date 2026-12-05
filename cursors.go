package turborel

// The cursors a connection has open [PROTOCOL Execute 'E']. A cursor ends
// with its transaction, but the server keeps it in the connection's table
// after a COMMIT or ROLLBACK, so the next Execute of its statement is
// refused, 24000, until it is closed (turborel#119). The driver notes each
// cursor it opens, takes those open as ended when the transaction ends,
// and closes an ended one before its statement is executed, fetched or
// deallocated again.

import (
	"context"
	"errors"
)

// cursorKey is a cursor: its statement's number and its own.
type cursorKey struct {
	statement uint32
	cursor    uint32
}

// openCursor is what the connection knows of a cursor it opened: whether
// it is scrollable, open past its last row, and whether its transaction
// ended.
type openCursor struct {
	scrollable bool
	ended      bool
}

// cursorOpened notes cursor key opened, of the batch it gave first: a
// forward cursor that gave its last row is closed.
func (c *Conn) cursorOpened(key cursorKey, scrollable, more bool) {
	if !scrollable && !more {
		delete(c.cursors, key)

		return
	}

	if c.cursors == nil {
		c.cursors = map[cursorKey]openCursor{}
	}

	c.cursors[key] = openCursor{scrollable: scrollable}
}

// cursorFetched notes a fetch of cursor key that gave more or not.
func (c *Conn) cursorFetched(key cursorKey, more bool) {
	if open, ok := c.cursors[key]; ok && !open.scrollable && !more {
		delete(c.cursors, key)
	}
}

// transactionEnded takes every cursor open as ended with its transaction.
func (c *Conn) transactionEnded() {
	for key, open := range c.cursors {
		open.ended = true
		c.cursors[key] = open
	}
}

// closeEnded closes each cursor of statement whose transaction ended, of
// the cursor number given or, with every, all of them; a cursor the
// server already closed is no failure.
func (c *Conn) closeEnded(ctx context.Context, statement, cursor uint32, every bool) error {
	for key, open := range c.cursors {
		if key.statement != statement || !open.ended || (!every && key.cursor != cursor) {
			continue
		}

		delete(c.cursors, key)

		err := c.completed(ctx, closeRequest{statement: statement, cursor: key.cursor})
		if failure, ok := errors.AsType[*Error](err); ok && failure.SQLState == sqlstateInvalidCursorState {
			continue
		}

		if err != nil {
			return err
		}
	}

	return nil
}
