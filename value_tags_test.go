package turborel

import (
	"go/ast"
	"go/parser"
	gotoken "go/token"
	"os"
	"reflect"
	"strings"
	"testing"
)

// valueOfEachType is one value of each type the driver sends, by its
// type's name.
func valueOfEachType(t *testing.T) map[string]Value {
	t.Helper()

	doc, err := NewJSON(Bool(true))
	if err != nil {
		t.Fatal(err)
	}

	return map[string]Value{
		"Null": Null{}, "Char": Char("a"), "Decimal": DecimalOf(1, 0), "Approx": Approx(1),
		"PluginValue": PluginValue{Type: "P"}, "Binary": Binary{1}, "Datetime": Datetime{Moment: MomentDate},
		"Interval": Interval{}, "Bool": Bool(true), "DecFloat": DecFloat{}, "Array": Array{Null{}},
		"Row": Row{Null{}}, "Multiset": Multiset{Null{}}, "LOB": LOB{Kind: BinaryLOB},
		"Locator": Locator{Kind: BinaryLOB}, "Structured": Structured{}, "Reference": Reference{1},
		"XML": XML("<a/>"), "UUID": UUID{}, "JSON": doc,
	}
}

// encoders gives the name of each type of the package that encodes
// itself as a value, read from the package's source.
func encoders(t *testing.T) []string {
	t.Helper()

	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	var names []string

	set := gotoken.NewFileSet()

	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".go") || strings.HasSuffix(file.Name(), "_test.go") {
			continue
		}

		parsed, err := parser.ParseFile(set, file.Name(), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}

		names = append(names, encodersOf(parsed)...)
	}

	return names
}

// encodersOf gives the name of each type of parsed's file that encodes
// itself as a value.
func encodersOf(parsed *ast.File) []string {
	var names []string

	for _, decl := range parsed.Decls {
		f, ok := decl.(*ast.FuncDecl)
		if !ok || f.Name.Name != "encodeValue" || f.Recv == nil {
			continue
		}

		if named, ok := f.Recv.List[0].Type.(*ast.Ident); ok {
			names = append(names, named.Name)
		}
	}

	return names
}

// TestNoValueOfLOBTag sends no value of a large object type's tag.
//
// Verifies: [PROTOCOL Values] no value has tag 18 or 19, the large object
// types' tags: of every type the driver encodes as a value, which a
// program cannot add to, as encoding is the package's own, the value is
// written with another tag, a large object's 20 or 21.
func TestNoValueOfLOBTag(t *testing.T) {
	t.Parallel()

	values := valueOfEachType(t)

	for _, name := range encoders(t) {
		v, ok := values[name]
		if !ok {
			t.Errorf("%s encodes a value and has no sample here", name)

			continue
		}

		var w writer

		v.encodeValue(&w)

		if tag := w.buf[0]; tag == tagCLOB || tag == tagBLOB || reflect.TypeOf(v).Name() != name {
			t.Errorf("%s is written with tag %d", name, tag)
		}
	}
}
