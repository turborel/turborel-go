package turborel

// Scrollable cursors [PROTOCOL Fetch 'F'] *(extension)*: granted scroll,
// a prepared query's cursor is opened scrollable, Execute's tail 23, and
// each Fetch moves it first by an orientation, its tail 24, the row moved
// to the first sent. database/sql has no scrollable cursor, so a program
// reaches them through the Conn.

import (
	"context"
	"strconv"
)

// The orientations' codes on the wire; NEXT is a Fetch with none.
const (
	orientNext byte = iota
	orientPrior
	orientFirst
	orientLast
	orientAbsolute
	orientRelative
)

// Orientation is how a Fetch moves a scrollable cursor before it sends
// rows: Next, Prior, First, Last, Absolute(j) or Relative(j). Its zero
// value is Next, the move of a Fetch of any cursor.
type Orientation struct {
	code byte
	j    int64
}

// Next moves to the row after the cursor's, as a Fetch of any cursor
// does.
func Next() Orientation { return Orientation{code: orientNext} }

// Prior moves to the row before the cursor's.
func Prior() Orientation { return Orientation{code: orientPrior} }

// First moves to the first row.
func First() Orientation { return Orientation{code: orientFirst} }

// Last moves to the last row.
func Last() Orientation { return Orientation{code: orientLast} }

// Absolute moves to the jth row, counted from the last if j is negative:
// Absolute(-1) is the last row.
func Absolute(j int64) Orientation { return Orientation{code: orientAbsolute, j: j} }

// Relative moves j rows on, or back if j is negative.
func Relative(j int64) Orientation { return Orientation{code: orientRelative, j: j} }

// String gives the orientation as SQL writes it, as ABSOLUTE -2.
func (o Orientation) String() string {
	words := [...]string{"NEXT", "PRIOR", "FIRST", "LAST", "ABSOLUTE", "RELATIVE"}

	word := words[o.code]
	if o.code == orientAbsolute || o.code == orientRelative {
		return word + " " + strconv.FormatInt(o.j, decimalRadix)
	}

	return word
}

// encode writes the orientation's tail, none of Next.
func (o Orientation) encode(w *writer) {
	if o.code == orientNext {
		return
	}

	w.u8(tailOrientation)
	w.u8(o.code)

	if o.code == orientAbsolute || o.code == orientRelative {
		w.u64(uint64(o.j)) //nolint:gosec // G115: an i64 is written as its u64, as the protocol says.
	}
}

// OpenScrollable runs the query st, opening its cursor of the program's
// number scrollable, and gives at most rows of its first rows, all if 0;
// it needs scroll granted, and cursors unless the cursor is 0. The cursor
// is read-only and stays open past its last row, until it is closed or
// the transaction ends; under autocommit, with fetch-ends granted, the
// transaction ends as it is closed.
func (c *Conn) OpenScrollable(
	ctx context.Context, st *Statement, cursor uint32, values []Value, rows uint32,
) (*Batch, error) {
	if err := c.needs(CapabilityScroll); err != nil {
		return nil, err
	}

	if err := c.needsCursor(cursor); err != nil {
		return nil, err
	}

	if err := c.closeEnded(ctx, st.number, cursor, false); err != nil {
		return nil, err
	}

	defer c.during(ctx)()

	req := executeRequest{
		statement: st.number, values: values, rows: rows, ends: c.autocommit && c.granted[CapabilityFetchEnds],
		attributes: c.requestAttributes(), cursor: cursor, scroll: true,
	}
	if err := c.send(req); err != nil {
		return nil, withCause(err, ctx.Err())
	}

	b, err := c.batch(ctx)
	if err == nil {
		c.cursorOpened(cursorKey{st.number, cursor}, true, true)
	}

	return b, err
}

// FetchScrolled moves st's scrollable cursor of the program's number by
// orientation, then gives at most rows rows, all if 0, the row moved to
// first and each after it the next. A move before the first row or after
// the last gives none, More false, and leaves the cursor there, open; a
// Fetch that fails leaves it where it was. More says the move found a
// row. Of a cursor not opened scrollable, an orientation other than Next
// is refused by the server, SQLSTATE 42000, the cursor left as it was.
func (c *Conn) FetchScrolled(
	ctx context.Context, st *Statement, cursor uint32, orientation Orientation, rows uint32,
) (*Batch, error) {
	if err := c.needs(CapabilityScroll); err != nil && orientation.code != orientNext {
		return nil, err
	}

	if err := c.needsCursor(cursor); err != nil {
		return nil, err
	}

	if err := c.closeEnded(ctx, st.number, cursor, false); err != nil {
		return nil, err
	}

	defer c.during(ctx)()

	req := fetchRequest{statement: st.number, rows: rows, cursor: cursor, orientation: orientation}
	if err := c.send(req); err != nil {
		return nil, withCause(err, ctx.Err())
	}

	return c.batch(ctx)
}

// batch reads a cursor's rows and whether it has more.
func (c *Conn) batch(ctx context.Context) (*Batch, error) {
	fetched, _, more, err := c.rows()
	if err != nil {
		return nil, withCause(err, ctx.Err())
	}

	return &Batch{Rows: fetched, More: more}, nil
}
