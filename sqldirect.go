package turborel

// A query of no arguments through database/sql, run as direct SQL by
// Query [PROTOCOL Query 'Q'] [DESIGN] D2: a statement that is direct SQL
// alone, as EXPLAIN, which no Prepare takes, runs as the turborel command
// runs it. Its rows are read from the connection a batch at a time as
// Next asks for them, the connection busy with them until they end or the
// rows are closed, which reads past the rest.

import (
	"context"
	"database/sql/driver"
	"io"
)

// direct runs query by Query, giving its rows as they come: of a
// statement not a query, none.
func (c *sqlConn) direct(ctx context.Context, query string) (driver.Rows, error) {
	conn := c.conn
	stop := conn.during(ctx)

	req := queryRequest{sql: query, ends: conn.autocommit, attributes: conn.requestAttributes()}
	if err := conn.send(req); err != nil {
		stop()

		return nil, withCause(err, ctx.Err())
	}

	rep, err := conn.receive()
	if err != nil {
		stop()

		return nil, withCause(err, ctx.Err())
	}

	switch r := rep.(type) {
	case descriptionReply:
		st := &Statement{columns: r.columns}

		return &sqlRows{ctx: ctx, conn: conn, st: st, streaming: true, stop: stop}, nil
	case completeReply:
		stop()

		return &sqlRows{ctx: ctx, conn: conn, st: &Statement{}}, nil
	case errorReply:
		stop()

		return nil, r.failure
	}

	stop()

	return nil, conn.lose("the server sent no result")
}

// streamed reads the query's next batch of rows, if none waits; at its
// completion the rows end. A row holding a locator, read by requests of
// its own, has every reply of the query read first.
func (r *sqlRows) streamed() error {
	if !r.streaming {
		return nil
	}

	if len(r.rows) > 0 && !holdsLocator(r.rows[0]) {
		return nil
	}

	for r.streaming && (len(r.rows) == 0 || holdsLocator(r.rows[0])) {
		if err := r.read(); err != nil {
			return err
		}
	}

	if len(r.rows) == 0 {
		return io.EOF
	}

	return nil
}

// read reads the query's next reply: a batch of rows kept, or its end.
func (r *sqlRows) read() error {
	rep, err := r.conn.receive()
	if err != nil {
		r.ended()

		return withCause(err, r.ctx.Err())
	}

	switch rr := rep.(type) {
	case rowsReply:
		r.rows = append(r.rows, rr.rows...)

		return nil
	case completeReply:
		r.ended()

		return nil
	case errorReply:
		r.ended()

		return rr.failure
	}

	r.ended()

	return r.conn.lose("the server broke off its rows")
}

// ended notes the query's replies all read.
func (r *sqlRows) ended() {
	r.streaming = false
	r.stop()
}

// drain reads past the query's rows not read, so the connection takes
// its next request.
func (r *sqlRows) drain() error {
	for r.streaming {
		r.rows = nil

		if err := r.read(); err != nil {
			return err
		}
	}

	return nil
}

// holdsLocator says whether row holds a large object by its locator.
func holdsLocator(row Row) bool {
	for _, v := range row {
		if _, ok := v.(Locator); ok {
			return true
		}
	}

	return false
}
