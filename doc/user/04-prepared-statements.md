# Prepared Statements

[Contents](README.md)

`Prepare` prepares a statement once, its dynamic parameters written `?`;
`Execute` runs it with a value for each, as many times as wanted.
`Parameters` gives the type each `?` takes, `Columns` a query's columns.
A prepared statement stays valid across transactions, until `Deallocate`
lets it go. The server holds at most SERVER.MAX_STATEMENTS of a
connection, 1024 by default, so a statement is let go of when done
with: by `Deallocate`, or by dropping it, as the connection deallocates
a statement the garbage collector found unreachable before it prepares
another.

```go
byID, _ := conn.Prepare(ctx, "SELECT NAME FROM STAFF WHERE ID = ?")
fmt.Println(len(byID.Parameters()), byID.Columns()[0].Name)
got, _ := conn.Execute(ctx, byID, []turborel.Value{turborel.DecimalOf(2, 0)})
fmt.Println(got.Rows[0][0])
// 1 NAME
// Grace
```

A value is cast to its `?`'s type. One longer than the column an INSERT
or UPDATE stores it in is cut to it, and the statement completes with
the warning 01004. A string compared with a column is never cut to the
column's length, so one longer matches nothing and warns of nothing. A
string longer than the longest of its kind, 32767 characters or octets,
is refused with SQLSTATE 07006.

A CALL takes a `?` for an OUT or INOUT parameter too. The connection
asks for `parameter-modes`; granted it, a CALL's `Parameters` are every
`?`, each with the `Mode` and `Ordinal` position of the procedure's
parameter whose argument holds it, and `Procedure` names the procedure.
`Inputs` are the `?`s `Execute` takes values for, the IN and INOUT
ones, and `Execute` gives the OUT and INOUT ones' values back as one
row of the CALL's `Columns`, one for each, in the procedure's order. Not
granted it, `Parameters` are the inputs alone, each IN.

```go
// CREATE PROCEDURE PAYROLL (IN RAISE DECIMAL(9,2), OUT TOTAL DECIMAL(11,2),
//     INOUT TAG VARCHAR(10)) READS SQL DATA
//     SELECT SUM(SALARY + RAISE), TAG || '!' INTO TOTAL, TAG FROM STAFF
payroll, _ := conn.Prepare(ctx, "CALL PAYROLL(?, ?, ?)")
for _, p := range payroll.Parameters() {
	fmt.Println(p.Mode, p.Ordinal)
}
got, _ := conn.Execute(ctx, payroll, []turborel.Value{turborel.DecimalOf(100, 0), turborel.Char("done")})
fmt.Println(got.Rows[0])
// IN 1
// OUT 2
// INOUT 3
// [133200.50 done!]
```

Through `database/sql`, an OUT `?` takes an `sql.Out`, which the CALL's
row fills, and an INOUT one an `sql.Out` with `In` set, its value sent
and filled again.

```go
var total turborel.Decimal
tag := "again"
_, err := db.ExecContext(ctx, "CALL PAYROLL(?, ?, ?)", 50, sql.Out{Dest: &total}, sql.Out{Dest: &tag, In: true})
fmt.Println(total, tag, err)
// 133100.50 again! <nil>
```

A column's `Type` is what its values are read by, and one type's tag
stands for several declared types: an INTEGER column's `Type` is an
exact numeric type of precision 10 and scale 0, as a DECIMAL(10,0)
one's is. The connection asks for `declared-types`; granted it, a
column's `Declared` holds the type it was declared with, its `Name` as
the Information Schema's DATA_TYPE gives it and its type `Written` as
SQL writes it. `TypeWritten` gives the declared type where the server
told it, else the type its tag says, NUMERIC(10,0) of that INTEGER
column.

```go
typed, _ := conn.Prepare(ctx, "SELECT ID, NAME, SALARY FROM STAFF")
for _, c := range typed.Columns() {
	fmt.Println(c.Name, c.Declared.Name, c.TypeWritten())
}
// ID INTEGER INTEGER
// NAME CHARACTER VARYING CHARACTER VARYING(20)
// SALARY DECIMAL DECIMAL(9,2)
```

## Cursors

`OpenCursor` runs a prepared query and gives its first rows, at most as
many as asked, all if 0; `Fetch` gives the next batch; each `Batch` says
whether the cursor has `More`. `CloseCursor` ends it before its last
row. Under autocommit, with fetch-ends granted, the cursor's transaction
ends as the cursor does: the fetch of its last row commits, a fetch that
fails rolls back, and closing it commits.

```go
all, _ := conn.Prepare(ctx, "SELECT NAME FROM STAFF ORDER BY ID")
batch, _ := conn.OpenCursor(ctx, all, nil, 1)
fmt.Println(batch.Rows, batch.More)
batch, _ = conn.Fetch(ctx, all, 0)
fmt.Println(batch.Rows, batch.More)
fmt.Println(conn.Deallocate(ctx, all))
// [[Ada]] true
// [[Grace]] false
// <nil>
```

With cursors granted, `OpenCursorNumbered`, `FetchNumbered` and
`CloseCursorNumbered` keep several cursors of one statement open at
once, each by a number of the program's. With describe granted,
`Describe` describes a statement again and `DescribeCursor` gives an open
cursor's columns. A cursor already open of a number fails, as do a fetch
or close of one not open, and deallocating a statement whose cursor is
open (SQLSTATE 24000); a statement deallocated is none such (26000).
A cursor ends with its transaction: one left open at COMMIT or ROLLBACK
is closed by the server, so its statement runs again with no Close, and
a fetch or close of the ended cursor is refused (24000).

## Scrollable cursors

A cursor read forward is the default. Granted `scroll`, which connecting
asks for, `OpenScrollable` opens a query's cursor scrollable, and
`FetchScrolled` moves it by an `Orientation` before it gives rows:
`Next()`, `Prior()`, `First()`, `Last()`, `Absolute(j)`, the jth row, counted
from the last if j is negative, or `Relative(j)`, j rows on or back. The
row moved to is the first given. A move off either end gives none and
leaves the cursor there, open until `CloseCursor`. A scrollable cursor
is read-only. `database/sql` has no scrollable cursor, so a program
reaches them through the `Conn`.

```go
all, _ := conn.Prepare(ctx, "SELECT NAME FROM STAFF ORDER BY ID")
batch, _ := conn.OpenScrollable(ctx, all, 0, nil, 1)
fmt.Println(batch.Rows, batch.More)
batch, _ = conn.FetchScrolled(ctx, all, 0, turborel.Last(), 1)
fmt.Println(batch.Rows, batch.More)
batch, _ = conn.FetchScrolled(ctx, all, 0, turborel.Prior(), 1)
fmt.Println(batch.Rows, batch.More)
batch, _ = conn.FetchScrolled(ctx, all, 0, turborel.Absolute(10), 1)
fmt.Println(batch.Rows, batch.More)
fmt.Println(conn.CloseCursor(ctx, all))
// [[Ada]] true
// [[Grace]] true
// [[Ada]] true
// [] false
// <nil>
```
