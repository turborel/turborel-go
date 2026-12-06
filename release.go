package turborel

// Statements a program lets go of [CLIENT Prepared statements]: a server
// holds at most SERVER.MAX_STATEMENTS prepared statements on a connection,
// 1024 by default, refusing the next with TB918. A statement is released
// by Deallocate, which database/sql's Stmt.Close, and the Rows and Exec
// of a query with arguments, call. One the program drops unreachable
// without Deallocate is released too: the garbage collector's cleanup
// notes its number, and the connection deallocates it before it prepares
// another, so ordinary use never reaches the server's limit.

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
)

// heldStatement is what every Statement of one prepared statement shares, the one
// Prepare gave and those Describe gives: whether it was deallocated. Its
// cleanup runs once none of them is reachable.
type heldStatement struct {
	freed *atomic.Bool
}

// dropped is a statement the program let go of: its number, of the
// numbering of epoch, and whether it was deallocated after all.
type dropped struct {
	queue  *dropQueue
	number uint32
	epoch  uint64
	freed  *atomic.Bool
}

// dropQueue is the statements a connection's program let go of, which
// the garbage collector's cleanups add to from goroutines of their own.
type dropQueue struct {
	mu   sync.Mutex
	list []dropped
}

// noteDropped queues d, unless it was deallocated: a cleanup.
func noteDropped(d dropped) {
	if d.freed.Load() {
		return
	}

	d.queue.mu.Lock()
	defer d.queue.mu.Unlock()

	d.queue.list = append(d.queue.list, d)
}

// hold gives st what its copies share, its number queued for release once
// none of them is reachable.
func (c *Conn) hold(st *Statement) {
	if c.drops == nil {
		c.drops = &dropQueue{}
	}

	h := &heldStatement{freed: new(atomic.Bool)}
	st.held = h
	runtime.AddCleanup(h, noteDropped, dropped{queue: c.drops, number: st.number, epoch: c.epoch, freed: h.freed})
}

// releaseDropped deallocates each statement the program let go of, of the
// connection's numbering now; one the server no longer holds, as after a
// Reset, is no failure.
func (c *Conn) releaseDropped(ctx context.Context) error {
	if c.drops == nil {
		return nil
	}

	c.drops.mu.Lock()
	list := c.drops.list
	c.drops.list = nil
	c.drops.mu.Unlock()

	for _, d := range list {
		if d.epoch != c.epoch || d.freed.Load() {
			continue
		}

		d.freed.Store(true)

		// A refusal that keeps the connection, of a statement already gone
		// or of a cursor still open, leaves it the server's to end.
		if err := c.completed(ctx, deallocateRequest{statement: d.number}); err != nil && c.lost != nil {
			return err
		}
	}

	return nil
}

// renumbered begins a new numbering of statements, as a pool's reset
// lets every statement go: those dropped before are not released again.
func (c *Conn) renumbered() {
	c.nextStatement = 0
	c.epoch++
}
