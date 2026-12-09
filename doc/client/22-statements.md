# Statements and Cursors

[Contents](README.md)

## NAME

`Query`, `Prepare`, `Execute`, cursors: running statements on a
connection.

## SYNOPSIS

```go
type Outcome struct {
	Columns    []Column
	Rows       []Row
	Completion Completion
}
func (o *Outcome) IsQuery() bool
type Sink interface {
	Columns(columns []Column)
	Rows(rows []Row)
}
type Streamed struct {
	Rows       uint64
	Completion Completion
}
type Completion struct {
	SQLCode    int32
	SQLState   string
	Active     bool
	Position   uint64
	Committed  bool
	More       bool
	Rows       uint64
	Counted    bool
	Generated  []string
	Conditions []*Error
	Time       *Timing
}
type Timing struct{ Total, Queued, Locks uint64 }
type Ran struct {
	Outcomes []*Outcome
	Failure  *Error
}

func (c *Conn) Query(ctx context.Context, sql string) (*Outcome, error)
func (c *Conn) QueryInto(ctx context.Context, sql string, sink Sink) (*Streamed, error)
func (c *Conn) QueryMany(ctx context.Context, sql string) (*Ran, error)
func (c *Conn) SetAutocommit(on bool)
func (c *Conn) Autocommit() bool
func (c *Conn) SetQueryAttributes(attributes []Attribute) error

func (c *Conn) Prepare(ctx context.Context, sql string) (*Statement, error)
func (s *Statement) Parameters() []Parameter
func (s *Statement) Inputs() []Parameter
func (s *Statement) Procedure() (QualifiedName, bool)
func (s *Statement) Columns() []Column
type Parameter struct {
	Varying bool
	Type    DataType
	Mode    ParameterMode
	Ordinal uint32
}
type ParameterMode uint8 // ModeIn 1, ModeInOut 2, ModeOut 4
func (m ParameterMode) String() string
type QualifiedName struct{ Schema, Name string }
type Column struct {
	Name     string
	Named    bool
	Type     DataType
	NotNull  bool
	Declared *Declared
}
type Declared struct{ Name, Written string }
func (c Column) TypeWritten() string
func (c *Conn) Execute(ctx context.Context, st *Statement, values []Value) (*Outcome, error)
func (c *Conn) OpenCursor(ctx context.Context, st *Statement, values []Value, rows uint32) (*Batch, error)
func (c *Conn) OpenCursorNumbered(ctx context.Context, st *Statement, cursor uint32, values []Value, rows uint32) (*Batch, error)
func (c *Conn) Fetch(ctx context.Context, st *Statement, rows uint32) (*Batch, error)
func (c *Conn) FetchNumbered(ctx context.Context, st *Statement, cursor, rows uint32) (*Batch, error)
func (c *Conn) OpenScrollable(ctx context.Context, st *Statement, cursor uint32, values []Value, rows uint32) (*Batch, error)
func (c *Conn) FetchScrolled(ctx context.Context, st *Statement, cursor uint32, orientation Orientation, rows uint32) (*Batch, error)
type Orientation struct{ /* unexported */ }
func Next() Orientation
func Prior() Orientation
func First() Orientation
func Last() Orientation
func Absolute(j int64) Orientation
func Relative(j int64) Orientation
func (o Orientation) String() string
func (c *Conn) CloseCursor(ctx context.Context, st *Statement) error
func (c *Conn) CloseCursorNumbered(ctx context.Context, st *Statement, cursor uint32) error
func (c *Conn) Describe(ctx context.Context, st *Statement) (*Statement, error)
func (c *Conn) DescribeCursor(ctx context.Context, st *Statement, cursor uint32) ([]Column, error)
func (c *Conn) Deallocate(ctx context.Context, st *Statement) error

func (c *Conn) RowsAffected() (uint64, bool)
func (c *Conn) LastGenerated() []string
func (c *Conn) ServerTime() *Timing
func (c *Conn) CommitPosition() (uint64, bool)
func (c *Conn) Conditions() []*Error
func (c *Conn) TakeConditions() []*Error
func (c *Conn) Warning() (string, bool)
func (c *Conn) Reset(ctx context.Context) error
func (c *Conn) ChangeUser(ctx context.Context, user string, mechanism Mechanism) error
func (c *Conn) ChangeUserAs(ctx context.Context, user, role string, mechanism Mechanism) error
```

## DESCRIPTION

`Query` sends a Query; a query is answered by its columns, its rows and
a completion, another statement by a completion. A statement that fails
before its first batch of rows is answered by its failure alone, no
columns given; one that fails once a batch was sent fails as its
failure comes, a `Sink` given the batches before it. Under autocommit the
request ends its transaction: committed as the statement succeeds,
rolled back as it fails. `QueryInto` gives the rows to a `Sink` a batch
at a time. `QueryMany` sends a text of several statements as one
request, with multi-statement granted.

`Prepare` prepares a statement under the connection's next number;
`Execute` runs it, a query's rows read whole, a CALL's output
parameters' values as one row of its columns; `OpenCursor` opens its
cursor and reads at most the rows asked for, `Fetch` more, each `Batch`
saying whether the cursor has more. A cursor other than 0 needs cursors,
`Describe` and `DescribeCursor` need describe.

The server holds at most SERVER.MAX_STATEMENTS prepared statements of a
connection, 1024 by default, and refuses the next, TB918. `Deallocate`
releases a statement. One the program drops unreachable without it is
released too: the garbage collector's cleanup notes it, and the
connection deallocates it before its next request, its refusal, as of
a cursor still open, left the server's. A pool's reset releases every
statement a borrower left, noted or not.

A transaction's end closes every cursor opened in it, forward or
scrollable, whatever ends it: COMMIT, ROLLBACK, a request that ends it,
an autocommit's end or a cursor's with fetch-ends. An Execute of its
statement opens the cursor anew, with no Close before it; a `Fetch` or
`FetchScrolled` of it fails, 24000, and so does `CloseCursor`, given as
it came.

Granted `scroll`, which connecting asks for, `OpenScrollable` opens a
query's cursor scrollable *(extension)*, Execute's tag 23, and
`FetchScrolled` moves it by an `Orientation` before it reads rows,
Fetch's tag 24: `Next()`, `Prior()`, `First()`, `Last()`, `Absolute(j)`, the
jth row, from the last if j is negative, or `Relative(j)`, j rows on or
back. The row moved to is the first given, each after it the next, and
`More` says the move found a row. A move before the first row or after
the last gives none, `More` false, and the cursor stays there and open,
past its last row too, until it is closed or the transaction ends. A
scrollable cursor is read-only. Without `scroll` granted, both refuse
before anything is sent, but `FetchScrolled` of `Next()`, a plain Fetch.
`database/sql` has no scrollable cursor, so a program reaches them
through the `Conn`, `sql.Conn.Raw` giving it.

A `Column` has its name, if it has one, the `Type` its values are read
by, and whether it is NOT NULL. Its `Declared` is the type it was
declared with, granted `declared-types`, which connecting asks for: its
name as the Information Schema's DATA_TYPE gives it, as INTEGER or
DECIMAL, and the type as SQL writes it, as DECIMAL(9,2); else nil.
`TypeWritten` gives the declared type where the server told it, else
the type its tag says, an exact numeric one as NUMERIC(10,0), an
approximate one as FLOAT(53). A `Parameter` is a `?`'s type, `Varying`
where the statement does not decide it.

Granted `parameter-modes`, which connecting asks for, a CALL's
`Parameters` are every `?` in the order written, its OUT ones too, each
with the `Mode` and `Ordinal` position of the procedure's parameter
whose argument holds it, and `Procedure` gives the procedure's specific
name. `Inputs` are the `?`s `Execute` takes values for, the IN and INOUT
ones; `Execute` gives the OUT and INOUT ones' values as one row of the
CALL's `Columns`. A `?` of another statement, or of a CALL whose modes
were not told, is IN, of `Ordinal` 0, and `Parameters` are the inputs.

A completion's tail is kept as the connection's last: `RowsAffected`
with row-counts, `LastGenerated` with generated-values, `ServerTime`
with row-counts, `CommitPosition` with commit-position, `Conditions` with
conditions, which `TakeConditions` takes. `Reset` and `ChangeUser` need reset and change-user. A session begins
with its user's default role, then the role Hello named; `Reset` sets
that role again, and `ChangeUser` begins with the new user's default
role, `ChangeUserAs` naming a role for it. A `ChangeUser` refused,
whatever its SQLSTATE, of class 28, 0P000 for the role or any other, or
a `Reset` refused as its role is granted no more (0P000), fails the
connection.

Each call takes a context; one done while its statement runs cancels it
on the server, by the protocol's Cancel, and the call's failure has the
context's error as its cause. A Cancel names the session, not the
statement, and cancels what the session runs as it arrives, so a call
that began one does not return until the server has taken it and
closed its connection: the statement may have ended first, and the
connection, a pool's or `database/sql`'s next caller's, runs nothing
more until then, so a late Cancel never reaches another statement. A connection opened over a program's
stream, which cannot reach its server again, gives the call up instead,
the connection lost.

## ERRORS

| SQLSTATE | When |
|---|---|
| 07006 | A string value longer than the longest of its kind, 32767 characters or octets, never cut |
| 42000 | An orientation other than `Next()` of a cursor not opened scrollable; the cursor left open where it was |
| 24000 | A cursor already open, or not open; a statement deallocated or replaced while its cursor is open |
| 26000 | A statement deallocated, or of no such number |
| 40002 | A commit, of autocommit, that failed |
| TB920 | SQLCODE -920: the statement was cancelled |
| 08006 | SQLCODE -919, before anything is sent, the connection kept: query attributes past the bounds a server takes |
| 08006 | SQLCODE -919, before anything is sent, the connection kept: `OpenScrollable`, or `FetchScrolled` of an orientation other than `Next()`, without `scroll` granted |
| 08006 | SQLCODE -919: a capability not granted, a reply out of its place or malformed, declared types not one for each column, or a parameter mode of no code or position of 0, among them; or the connection lost |
| TB916 | SQLCODE -916: a reply holding a value the driver cannot take, the rest of the statement's replies read past, the connection kept; past turborel's limits, -900 (0A000) |

## EXAMPLES

The examples of [Running Queries](../user/03-queries.md), [Prepared Statements](../user/04-prepared-statements.md) and [Transactions](../user/05-transactions.md).

## STANDARD

[PROTOCOL Query 'Q'], [PROTOCOL Prepare 'P'], [PROTOCOL Execute 'E'], [PROTOCOL Fetch 'F'], [PROTOCOL Close 'C'], [PROTOCOL Deallocate 'D'], [PROTOCOL Describe 'Y'], [PROTOCOL Prepared 'P'], [PROTOCOL Description 'D'], [PROTOCOL Declared types], [PROTOCOL Parameter modes], [PROTOCOL Complete 'K'] and [PROTOCOL The tail] of [The Native Protocol](https://github.com/turborel/turborel/blob/main/doc/client/05-protocol.md); [CLIENT Running statements], [CLIENT Prepared statements] and [CLIENT Controlling the session] of [The Client Library](https://github.com/turborel/turborel/blob/main/doc/client/03-library.md).

## SEE ALSO

[Values](23-values.md), [Pipelines](27-pipelines.md), [Errors](30-errors.md).
