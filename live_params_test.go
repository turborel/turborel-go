package turborel

import (
	"bytes"
	"context"
	"io"
	"slices"
	"strings"
	"testing"
)

// TestLiveRowsOfLOBMarks inserts large objects bound beside shorter
// literals in another row.
//
// Verifies: [CLIENT Large objects] a `?` in a row of an INSERT of several
// rows takes its object column's type, so a 4 MiB BLOB and an 80 KB CLOB
// bound in the first row, beside X'0102' and 'short' in the second, are
// stored whole and read back octet for octet [PROTOCOL Execute 'E'].
func TestLiveRowsOfLOBMarks(t *testing.T) {
	t.Parallel()

	c := liveSchema(t, "MARKS_TEST")
	mustRun(t, c, "CREATE TABLE MARKS_TEST.SCANS (ID INTEGER, B BLOB(10M), C CLOB(1M))")

	ctx := context.Background()
	blob := make([]byte, 4<<20)

	for i := range blob {
		blob[i] = byte(i % 251)
	}

	clob := strings.Repeat("abcdé", 16000)

	insert, err := c.Prepare(ctx, "INSERT INTO MARKS_TEST.SCANS VALUES (1, ?, ?), (2, X'0102', 'short')")
	if err != nil {
		t.Fatal(err)
	}

	values := []Value{LOB{Kind: BinaryLOB, Octets: blob}, LOB{Kind: CharacterLOB, Octets: []byte(clob)}}

	done, err := c.Execute(ctx, insert, values)
	if err != nil || done.Completion.SQLState != "00000" {
		t.Fatalf("INSERT gave %+v, %v", done, err)
	}

	var read [][]byte

	for _, row := range mustRun(t, c, "SELECT B, C FROM MARKS_TEST.SCANS ORDER BY ID").Rows {
		for _, v := range row {
			lob, _ := v.(LargeObject)

			all, err := io.ReadAll(c.NewLOBReader(ctx, lob))
			if err != nil {
				t.Fatal(err)
			}

			read = append(read, all)
		}
	}

	want := [][]byte{blob, []byte(clob), {1, 2}, []byte("short")}
	if !slices.EqualFunc(read, want, bytes.Equal) {
		t.Errorf("read back %d values, not as stored", len(read))
	}
}

// TestLiveMarkCut warns of a `?`'s value cut to its column's type.
//
// Verifies: [CLIENT Running statements] a `?`'s value longer than the
// column it is stored in is cut to that type as it is cast, and the
// statement completes with the warning 01004, executed again too: an
// INSERT's and an UPDATE's value; a value that fits warns of nothing; a
// comparison operand is never cut, so a longer string matches no row and
// warns of nothing, with ORDER BY or without, and the value it would be
// cut to matches; the longest string, 32767 characters or octets, is
// taken and matches nothing, and one longer is refused with 07006, never
// cut; a literal too long refused, 22001
// [CLIENT Prepared statements].
func TestLiveMarkCut(t *testing.T) {
	t.Parallel()

	c := liveSchema(t, "CUT_TEST")
	mustRun(t, c, "CREATE TABLE CUT_TEST.V (K INTEGER, S VARCHAR(5))")

	cut := func(sql string, values ...Value) *Outcome {
		t.Helper()

		st, err := c.Prepare(context.Background(), sql)
		if err != nil {
			t.Fatal(err)
		}

		o, err := c.Execute(context.Background(), st, values)
		if err != nil {
			t.Fatalf("%s: %v", sql, err)
		}

		return o
	}

	for k := range int64(2) {
		o := cut("INSERT INTO CUT_TEST.V VALUES (?, ?)", DecimalOf(k+1, 0), Char("abcdefgh"))
		if o.Completion.SQLState != "01004" {
			t.Errorf("insert %d completed %s", k+1, o.Completion.SQLState)
		}
	}

	if o := cut("INSERT INTO CUT_TEST.V VALUES (3, ?)", Char("abc")); o.Completion.SQLState != "00000" {
		t.Errorf("a value that fits completed %s", o.Completion.SQLState)
	}

	_, err := c.Query(context.Background(), "INSERT INTO CUT_TEST.V VALUES (4, 'abcdefgh')")
	assertState(t, err, "22001")

	if o := cut("UPDATE CUT_TEST.V SET S = ? WHERE K = 3", Char("uvwxyz")); o.Completion.SQLState != "01004" {
		t.Errorf("update completed %s", o.Completion.SQLState)
	}

	comparedUncut(t, c, cut)

	if got := mustRun(t, c, "SELECT S FROM CUT_TEST.V ORDER BY K").Rows; len(got) != 3 || got[0][0] != Char("abcde") ||
		got[2][0] != Char("uvwxy") {
		t.Errorf("stored %v", got)
	}
}

// comparedUncut checks a comparison operand is never cut: a longer string
// matches no row, warning of nothing, the stored value matches, and one
// past the longest string is refused, 07006.
func comparedUncut(t *testing.T, c *Conn, cut func(sql string, values ...Value) *Outcome) {
	t.Helper()

	for _, order := range []string{" ORDER BY K", ""} {
		compared := cut("SELECT K FROM CUT_TEST.V WHERE S = ?"+order, Char("abcdefgh"))
		if state, _ := c.Warning(); state != "" || len(compared.Rows) != 0 {
			t.Errorf("a comparison%s gave %v, %s", order, compared.Rows, state)
		}

		if fits := cut("SELECT K FROM CUT_TEST.V WHERE S = ?"+order, Char("abcde")); len(fits.Rows) != 2 {
			t.Errorf("a comparison%s of the stored value gave %v", order, fits.Rows)
		}
	}

	longest, err := c.Prepare(context.Background(), "SELECT K FROM CUT_TEST.V WHERE S = ?")
	if err != nil {
		t.Fatal(err)
	}

	if got := cut("SELECT K FROM CUT_TEST.V WHERE S = ?", Char(strings.Repeat("a", 32767))); len(got.Rows) != 0 {
		t.Errorf("the longest string matched %v", got.Rows)
	}

	_, err = c.Execute(context.Background(), longest, []Value{Char(strings.Repeat("a", 32768))})
	assertState(t, err, "07006")

	comparedOctets(t, c, cut)
}

// comparedOctets checks a binary comparison operand is never cut: the
// longest, 32767 octets, is taken and matches nothing, and one octet more
// is refused, 07006.
func comparedOctets(t *testing.T, c *Conn, cut func(sql string, values ...Value) *Outcome) {
	t.Helper()

	mustRun(t, c, "CREATE TABLE CUT_TEST.B (K INTEGER, B BINARY VARYING(5))")
	cut("INSERT INTO CUT_TEST.B VALUES (1, ?)", Binary(bytes.Repeat([]byte{1}, 5)))

	const compare = "SELECT K FROM CUT_TEST.B WHERE B = ?"

	if got := cut(compare, Binary(bytes.Repeat([]byte{1}, 32767))); len(got.Rows) != 0 {
		t.Errorf("the longest binary string matched %v", got.Rows)
	}

	if got := cut(compare, Binary(bytes.Repeat([]byte{1}, 5))); len(got.Rows) != 1 {
		t.Errorf("the stored binary string matched %v", got.Rows)
	}

	past, err := c.Prepare(context.Background(), compare)
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.Execute(context.Background(), past, []Value{Binary(bytes.Repeat([]byte{1}, 32768))})
	assertState(t, err, "07006")
}
