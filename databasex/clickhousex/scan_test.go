package clickhousex

import (
	"errors"
	"testing"
)

func TestLiteralParserAndCompositeSources(t *testing.T) {
	// Escapes, nested structures and NULL.
	raw, err := parseLiteral(`['a\'b', "c\"d", [1, 2], {'k': NULL}]`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	list, ok := raw.([]any)
	if !ok || len(list) != 4 {
		t.Fatalf("unexpected raw: %#v", raw)
	}
	if list[0] != `a'b` || list[1] != `c"d` {
		t.Fatalf("escapes: %#v", list[:2])
	}
	if _, err := parseLiteral("[1,2"); err == nil {
		t.Fatal("unterminated list accepted")
	}

	// Native Go inputs.
	var arr Array[Int32]
	if err := arr.Scan([]int32{1, 2, 3}); err != nil || len(arr.Values) != 3 || arr.Values[0].Int32 != 1 {
		t.Fatalf("native slice: %+v %v", arr, err)
	}
	var m Map[String, Int32]
	nativeMap := map[String]Int32{String{String: "a", Valid: true}: {Int32: 2, Valid: true}}
	if err := m.Scan(nativeMap); err != nil || len(m.Entries) != 1 || m.Entries[0].Value.Int32 != 2 {
		t.Fatalf("native map: %+v %v", m, err)
	}
	tuple := Tuple2[String, Int32]{Names: []string{"name", "n"}}
	if err := tuple.Scan(map[string]any{"name": "x", "n": int32(3)}); err != nil || tuple.F1.String != "x" || tuple.F2.Int32 != 3 {
		t.Fatalf("named tuple map: %+v %v", tuple, err)
	}
}

func TestErrorWrapping(t *testing.T) {
	var f Float32
	err := f.Scan(1e300)
	if !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("Float32 overflow error = %v", err)
	}
	if _, err := NewDecimalFromString("bad"); !errors.Is(err, ErrInvalidDecimal) {
		t.Fatalf("decimal error = %v", err)
	}
	var tm Time
	if err := tm.Scan("1:2"); !errors.Is(err, ErrInvalidTime) {
		t.Fatalf("time error = %v", err)
	}
	var iv Interval
	if err := iv.Scan("4 FORTNIGHT"); !errors.Is(err, ErrInvalidInterval) {
		t.Fatalf("interval error = %v", err)
	}
}

func TestIntervalAliases(t *testing.T) {
	var d IntervalDay
	d.Unit = IntervalUnitDay
	if err := d.Scan("7"); err != nil || d.Count != 7 || d.Unit != IntervalUnitDay {
		t.Fatalf("interval alias: %+v %v", d, err)
	}
	if d.Unit.TypeName() != TypeIntervalDay {
		t.Fatalf("type name = %s", d.Unit.TypeName())
	}
}

func TestStringAndBoolCoercion(t *testing.T) {
	var b Bool
	if err := b.Scan("1"); err != nil || !b.Bool {
		t.Fatalf("bool string: %+v %v", b, err)
	}
	if err := b.Scan("not-bool"); err == nil {
		t.Fatal("bool accepted invalid string")
	}
	var f Float64
	if err := f.Scan("nan"); err != nil || f.Float64 == f.Float64 {
		t.Fatalf("float nan: %+v %v", f, err)
	}
	var s String
	if err := s.Scan([]byte("bytes")); err != nil || s.String != "bytes" {
		t.Fatalf("string bytes: %+v %v", s, err)
	}
}
