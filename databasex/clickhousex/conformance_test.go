package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

type nullable interface {
	Scan(src any) error
	Value() (driver.Value, error)
	MarshalJSON() ([]byte, error)
	UnmarshalJSON(data []byte) error
}

func valuesEqual(a any, b any) bool {
	at, aok := a.(time.Time)
	bt, bok := b.(time.Time)
	if aok && bok {
		return at.Equal(bt)
	}
	return reflect.DeepEqual(a, b)
}

func TestTypeConformance(t *testing.T) {
	dateTime := time.Date(2024, 1, 2, 3, 4, 5, 123456000, time.UTC)
	date := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	const testUUID = "550e8400-e29b-41d4-a716-446655440000"

	cases := []struct {
		name      string
		new       func() nullable
		src       any
		wantValue any
		wantJSON  string
	}{
		{"Bool", func() nullable { return &Bool{} }, true, true, "true"},
		{"Int8", func() nullable { return &Int8{} }, int64(-128), int64(-128), "-128"},
		{"Int16", func() nullable { return &Int16{} }, int64(-32768), int64(-32768), "-32768"},
		{"Int32", func() nullable { return &Int32{} }, int64(-2147483648), int64(-2147483648), "-2147483648"},
		{"Int64", func() nullable { return &Int64{} }, int64(-9223372036854775808), int64(-9223372036854775808), "-9223372036854775808"},
		{"Int128", func() nullable { return &Int128{} }, "-170141183460469231731687303715884105728", "-170141183460469231731687303715884105728", "-170141183460469231731687303715884105728"},
		{"Int256", func() nullable { return &Int256{} }, "1234567890123456789012345678901234567890", "1234567890123456789012345678901234567890", "1234567890123456789012345678901234567890"},
		{"Int512", func() nullable { return &Int512{} }, "-57896044618658097711785492504343953926634992332820282019728792003956564819968", "-57896044618658097711785492504343953926634992332820282019728792003956564819968", "-57896044618658097711785492504343953926634992332820282019728792003956564819968"},
		{"UInt8", func() nullable { return &UInt8{} }, uint64(255), uint64(255), "255"},
		{"UInt16", func() nullable { return &UInt16{} }, uint64(65535), uint64(65535), "65535"},
		{"UInt32", func() nullable { return &UInt32{} }, uint64(4294967295), uint64(4294967295), "4294967295"},
		{"UInt64", func() nullable { return &UInt64{} }, uint64(18446744073709551615), uint64(18446744073709551615), "18446744073709551615"},
		{"UInt128", func() nullable { return &UInt128{} }, "340282366920938463463374607431768211455", "340282366920938463463374607431768211455", "340282366920938463463374607431768211455"},
		{"UInt256", func() nullable { return &UInt256{} }, "123456789012345678901234567890", "123456789012345678901234567890", "123456789012345678901234567890"},
		{"UInt512", func() nullable { return &UInt512{} }, "12345678901234567890123456789012345678901234567890", "12345678901234567890123456789012345678901234567890", "12345678901234567890123456789012345678901234567890"},
		{"Float32", func() nullable { return &Float32{} }, float32(1.5), float64(1.5), "1.5"},
		{"Float64", func() nullable { return &Float64{} }, float64(2.25), float64(2.25), "2.25"},
		{"BFloat16", func() nullable { return &BFloat16{} }, float32(1.5), float64(1.5), "1.5"},
		{"Decimal", func() nullable { return &Decimal{} }, []byte("123.4500"), "123.4500", "123.4500"},
		{"String", func() nullable { return &String{} }, "hello", "hello", `"hello"`},
		{"Date", func() nullable { return &Date{} }, []byte("2024-01-02"), date, `"2024-01-02"`},
		{"DateTime", func() nullable { return &DateTime{} }, []byte("2024-01-02 03:04:05.123456"), dateTime, `"2024-01-02T03:04:05.123456Z"`},
		{"Time", func() nullable { return &Time{} }, "12:34:56.789", "12:34:56.789", `"12:34:56.789"`},
		{"IPv4", func() nullable { return &IPv4{} }, "192.168.1.1", "192.168.1.1", `"192.168.1.1"`},
		{"IPv6", func() nullable { return &IPv6{} }, "2001:db8::1", "2001:db8::1", `"2001:db8::1"`},
		{"UUID", func() nullable { return &UUID{} }, testUUID, testUUID, `"` + testUUID + `"`},
		{"Enum", func() nullable { return &Enum{} }, []byte("a"), "a", `"a"`},
		{"Point", func() nullable { return &Point{} }, "(1.5,2.5)", "(1.5,2.5)", `{"x":1.5,"y":2.5}`},
		{"Ring", func() nullable { return &Ring{} }, "[(0,0),(1,1)]", "[(0,0),(1,1)]", `[{"x":0,"y":0},{"x":1,"y":1}]`},
		{"LineString", func() nullable { return &LineString{} }, "[(0,0),(1,1)]", "[(0,0),(1,1)]", `[{"x":0,"y":0},{"x":1,"y":1}]`},
		{"MultiPoint", func() nullable { return &MultiPoint{} }, "[(0,0),(1,1)]", "[(0,0),(1,1)]", `[{"x":0,"y":0},{"x":1,"y":1}]`},
		{"Polygon", func() nullable { return &Polygon{} }, "[[(0,0),(1,0)]]", "[[(0,0),(1,0)]]", `[[{"x":0,"y":0},{"x":1,"y":0}]]`},
		{"MultiLineString", func() nullable { return &MultiLineString{} }, "[[(0,0),(1,0)]]", "[[(0,0),(1,0)]]", `[[{"x":0,"y":0},{"x":1,"y":0}]]`},
		{"MultiPolygon", func() nullable { return &MultiPolygon{} }, "[[[(0,0),(1,0)]]]", "[[[(0,0),(1,0)]]]", `[[[{"x":0,"y":0},{"x":1,"y":0}]]]`},
		{"Interval", func() nullable { return &Interval{} }, "4 DAY", "4", `"4 DAY"`},
		{"Expression", func() nullable { return &Expression{} }, "x + 1", "x + 1", `"x + 1"`},
		{"AggregateFunction", func() nullable { return &AggregateFunction{} }, []byte{1, 2, 3}, []byte{1, 2, 3}, `"AQID"`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := tc.new()
			if err := v.Scan(tc.src); err != nil {
				t.Fatalf("Scan(%v): %v", tc.src, err)
			}
			got, err := v.Value()
			if err != nil {
				t.Fatalf("Value(): %v", err)
			}
			if !valuesEqual(got, tc.wantValue) {
				t.Fatalf("Value() = %#v, want %#v", got, tc.wantValue)
			}
			js, err := v.MarshalJSON()
			if err != nil {
				t.Fatalf("MarshalJSON(): %v", err)
			}
			if string(js) != tc.wantJSON {
				t.Fatalf("MarshalJSON() = %s, want %s", js, tc.wantJSON)
			}
			u := tc.new()
			if err := u.UnmarshalJSON([]byte(tc.wantJSON)); err != nil {
				t.Fatalf("UnmarshalJSON(%s): %v", tc.wantJSON, err)
			}
			got2, err := u.Value()
			if err != nil {
				t.Fatalf("Value() after unmarshal: %v", err)
			}
			if !valuesEqual(got2, tc.wantValue) {
				t.Fatalf("after UnmarshalJSON Value() = %#v, want %#v", got2, tc.wantValue)
			}
		})

		t.Run(tc.name+"/null", func(t *testing.T) {
			v := tc.new()
			if err := v.Scan(tc.src); err != nil {
				t.Fatalf("Scan(src): %v", err)
			}
			if err := v.Scan(nil); err != nil {
				t.Fatalf("Scan(nil): %v", err)
			}
			got, err := v.Value()
			if err != nil {
				t.Fatalf("Value(): %v", err)
			}
			if got != nil {
				t.Fatalf("Value() = %#v, want nil", got)
			}
			js, err := v.MarshalJSON()
			if err != nil {
				t.Fatalf("MarshalJSON(): %v", err)
			}
			if string(js) != "null" {
				t.Fatalf("MarshalJSON() = %s, want null", js)
			}
			if err := v.UnmarshalJSON([]byte("null")); err != nil {
				t.Fatalf("UnmarshalJSON(null): %v", err)
			}
			got, _ = v.Value()
			if got != nil {
				t.Fatalf("Value() after null = %#v, want nil", got)
			}
		})
	}
}

func TestNothing(t *testing.T) {
	var v Nothing
	if err := v.Scan(nil); err != nil {
		t.Fatalf("Scan(nil): %v", err)
	}
	got, err := v.Value()
	if err != nil || got != nil {
		t.Fatalf("Value() = %#v, %v", got, err)
	}
	js, err := v.MarshalJSON()
	if err != nil || string(js) != "null" {
		t.Fatalf("MarshalJSON() = %s, %v", js, err)
	}
	if err := v.UnmarshalJSON([]byte("null")); err != nil {
		t.Fatalf("UnmarshalJSON(null): %v", err)
	}
	if err := v.Scan("x"); err == nil {
		t.Fatal("Scan(non-null) succeeded")
	}
	if err := v.UnmarshalJSON([]byte(`"x"`)); err == nil {
		t.Fatal("UnmarshalJSON(non-null) succeeded")
	}
}

func TestTypeAliases(t *testing.T) {
	var b Bool = Boolean{Bool: true, Valid: true}
	var _ Boolean = b
	var s String = FixedString{String: "x", Valid: true}
	var _ FixedString = s
	var d Date = Date32{Time: time.Now(), Valid: true}
	var _ Date32 = d
	var dt DateTime = DateTime64{Time: time.Now(), Valid: true}
	var _ DateTime64 = dt
	var tm Time = Time64{Duration: time.Second, Valid: true}
	var _ Time64 = tm
	var dec Decimal = Decimal512{Valid: false}
	var _ Decimal32 = dec
	var _ Decimal64 = dec
	var _ Decimal128 = dec
	var _ Decimal256 = dec
	var _ Decimal512 = dec
	var e Enum = Enum8{String: "a", Valid: true}
	var _ Enum16 = e
	var arr Array[Int32] = Nested[Int32]{Values: []Int32{{Int32: 1, Valid: true}}, Valid: true}
	var _ Nested[Int32] = arr
	var geo Geometry = Variant7[Point, MultiPoint, Ring, LineString, MultiLineString, Polygon, MultiPolygon]{Index: 1, Valid: true}
	if geo.Index != 1 {
		t.Fatal("geometry alias mismatch")
	}
}

func TestGenericConformance(t *testing.T) {
	// JSON
	t.Run("JSON", func(t *testing.T) {
		type doc struct {
			Name string `json:"name"`
			Age  int    `json:"age"`
		}
		var j JSON[doc]
		if err := j.Scan([]byte(`{"name":"bob","age":30}`)); err != nil {
			t.Fatalf("Scan: %v", err)
		}
		if !j.Valid || j.Data.Name != "bob" || j.Data.Age != 30 {
			t.Fatalf("unexpected value: %+v", j)
		}
		v, err := j.Value()
		if err != nil {
			t.Fatalf("Value: %v", err)
		}
		if string(v.([]byte)) != `{"name":"bob","age":30}` {
			t.Fatalf("Value = %s", v)
		}
		js, _ := j.MarshalJSON()
		if string(js) != `{"name":"bob","age":30}` {
			t.Fatalf("MarshalJSON = %s", js)
		}
		var j2 JSON[doc]
		if err := j2.UnmarshalJSON(js); err != nil || j2.Data != j.Data {
			t.Fatalf("round trip: %+v %v", j2, err)
		}
		var raw JSON[json.RawMessage]
		if err := raw.Scan(`{"a":1}`); err != nil || string(raw.Data) != `{"a":1}` {
			t.Fatalf("raw: %+v %v", raw, err)
		}
		var nul JSON[doc]
		if err := nul.UnmarshalJSON([]byte("null")); err != nil || nul.Valid {
			t.Fatalf("null: %+v %v", nul, err)
		}
	})

	t.Run("Array", func(t *testing.T) {
		var a Array[Int32]
		if err := a.Scan("[1,2,3]"); err != nil {
			t.Fatalf("Scan: %v", err)
		}
		if len(a.Values) != 3 || a.Values[2].Int32 != 3 {
			t.Fatalf("unexpected %+v", a)
		}
		v, _ := a.Value()
		if v != "[1,2,3]" {
			t.Fatalf("Value = %v", v)
		}
		js, _ := a.MarshalJSON()
		if string(js) != "[1,2,3]" {
			t.Fatalf("JSON = %s", js)
		}
		var a2 Array[Int32]
		if err := a2.UnmarshalJSON(js); err != nil || len(a2.Values) != 3 {
			t.Fatalf("roundtrip: %+v %v", a2, err)
		}
		var sa Array[String]
		if err := sa.Scan(`['a', 'b c']`); err != nil {
			t.Fatalf("string array: %v", err)
		}
		v, _ = sa.Value()
		if v != `['a','b c']` {
			t.Fatalf("string array Value = %v", v)
		}
		js, _ = sa.MarshalJSON()
		if string(js) != `["a","b c"]` {
			t.Fatalf("string array JSON = %s", js)
		}
		var nested Array[Array[Float64]]
		if err := nested.Scan("[[1.5,2],[3]]"); err != nil {
			t.Fatalf("nested: %v", err)
		}
		v, _ = nested.Value()
		if v != "[[1.5,2],[3]]" {
			t.Fatalf("nested Value = %v", v)
		}
		var empty Array[Int32]
		if err := empty.Scan("[]"); err != nil || !empty.Valid || len(empty.Values) != 0 {
			t.Fatalf("empty: %+v %v", empty, err)
		}
		js, _ = empty.MarshalJSON()
		if string(js) != "[]" {
			t.Fatalf("empty JSON = %s", js)
		}
		var null Array[Int32]
		if err := null.Scan(nil); err != nil || null.Valid {
			t.Fatalf("null: %+v %v", null, err)
		}
		js, _ = null.MarshalJSON()
		if string(js) != "null" {
			t.Fatalf("null JSON = %s", js)
		}
	})

	t.Run("Map", func(t *testing.T) {
		var m Map[String, Int32]
		if err := m.Scan(`{'a':1,'b':2}`); err != nil {
			t.Fatalf("Scan: %v", err)
		}
		if len(m.Entries) != 2 || m.Entries[0].Key.String != "a" || m.Entries[1].Value.Int32 != 2 {
			t.Fatalf("unexpected %+v", m)
		}
		v, _ := m.Value()
		if v != `{'a':1,'b':2}` {
			t.Fatalf("Value = %v", v)
		}
		js, _ := m.MarshalJSON()
		if string(js) != `{"a":1,"b":2}` {
			t.Fatalf("JSON = %s", js)
		}
		var m2 Map[String, Int32]
		if err := m2.UnmarshalJSON(js); err != nil || len(m2.Entries) != 2 || m2.Entries[1].Key.String != "b" {
			t.Fatalf("roundtrip: %+v %v", m2, err)
		}
		var dup Map[String, Int32]
		if err := dup.Scan(`{'a':1,'a':2}`); err != nil || len(dup.Entries) != 2 {
			t.Fatalf("duplicate map: %+v %v", dup, err)
		}
		var ik Map[Int32, String]
		if err := ik.UnmarshalJSON([]byte(`{"1":"x"}`)); err != nil || len(ik.Entries) != 1 || ik.Entries[0].Key.Int32 != 1 {
			t.Fatalf("int key map: %+v %v", ik, err)
		}
		v, _ = ik.Value()
		if v != `{1:'x'}` {
			t.Fatalf("int key Value = %v", v)
		}
	})

	t.Run("Tuple", func(t *testing.T) {
		var tp Tuple2[String, Int64]
		if err := tp.Scan(`('x',42)`); err != nil {
			t.Fatalf("Scan: %v", err)
		}
		if tp.F1.String != "x" || tp.F2.Int64 != 42 || !tp.Valid {
			t.Fatalf("unexpected %+v", tp)
		}
		v, _ := tp.Value()
		if v != `('x',42)` {
			t.Fatalf("Value = %v", v)
		}
		js, _ := tp.MarshalJSON()
		if string(js) != `["x",42]` {
			t.Fatalf("JSON = %s", js)
		}
		tp.Names = []string{"name", "id"}
		js, _ = tp.MarshalJSON()
		if string(js) != `{"name":"x","id":42}` {
			t.Fatalf("named JSON = %s", js)
		}
		var tp2 Tuple2[String, Int64]
		tp2.Names = []string{"name", "id"}
		if err := tp2.UnmarshalJSON(js); err != nil || tp2.F1.String != "x" || tp2.F2.Int64 != 42 {
			t.Fatalf("named roundtrip: %+v %v", tp2, err)
		}
		var arr Tuple2[String, Int64]
		if err := arr.UnmarshalJSON([]byte(`["y",7]`)); err != nil || arr.F1.String != "y" || arr.F2.Int64 != 7 {
			t.Fatalf("array roundtrip: %+v %v", arr, err)
		}
		var tp3 Tuple3[Int32, String, Array[Int32]]
		if err := tp3.Scan(`(1,'a',[2,3])`); err != nil {
			t.Fatalf("tuple3: %v", err)
		}
		v, _ = tp3.Value()
		if v != `(1,'a',[2,3])` {
			t.Fatalf("tuple3 Value = %v", v)
		}
	})

	t.Run("Variant", func(t *testing.T) {
		var v Variant2[Int32, String]
		if err := v.Scan(int64(42)); err != nil || v.Index != 1 || v.V1.Int32 != 42 {
			t.Fatalf("int variant: %+v %v", v, err)
		}
		val, _ := v.Value()
		if val != int64(42) {
			t.Fatalf("Value = %#v", val)
		}
		js, _ := v.MarshalJSON()
		if string(js) != "42" {
			t.Fatalf("JSON = %s", js)
		}
		if err := v.Scan("hello"); err != nil || v.Index != 2 || v.V2.String != "hello" {
			t.Fatalf("string variant: %+v %v", v, err)
		}
		js, _ = v.MarshalJSON()
		if string(js) != `"hello"` {
			t.Fatalf("string JSON = %s", js)
		}
		var j Variant3[Int32, String, Array[Int32]]
		if err := j.UnmarshalJSON([]byte("[1,2]")); err != nil || j.Index != 3 {
			t.Fatalf("variant array: %+v %v", j, err)
		}
		v2, _ := j.Value()
		if v2 != "[1,2]" {
			t.Fatalf("variant array Value = %#v", v2)
		}
		var nul Variant2[Int32, String]
		if err := nul.UnmarshalJSON([]byte("null")); err != nil || nul.Valid {
			t.Fatalf("variant null: %+v %v", nul, err)
		}
	})

	t.Run("Dynamic", func(t *testing.T) {
		var d Dynamic[Variant2[Int32, String]]
		if err := d.Scan(int64(7)); err != nil || d.Data.Index != 1 || d.Data.V1.Int32 != 7 {
			t.Fatalf("dynamic int: %+v %v", d, err)
		}
		v, _ := d.Value()
		if v != int64(7) {
			t.Fatalf("Value = %#v", v)
		}
		if err := d.Scan("abc"); err != nil || d.Data.Index != 2 {
			t.Fatalf("dynamic string: %+v %v", d, err)
		}
		var anyD Dynamic[any]
		if err := anyD.Scan("abc"); err != nil || anyD.Data != "abc" {
			t.Fatalf("dynamic any: %+v %v", anyD, err)
		}
		js, _ := anyD.MarshalJSON()
		if string(js) != `"abc"` {
			t.Fatalf("dynamic JSON = %s", js)
		}
		var d2 Dynamic[Variant2[Int32, String]]
		if err := d2.UnmarshalJSON([]byte(`"xyz"`)); err != nil || d2.Data.Index != 2 {
			t.Fatalf("dynamic unmarshal: %+v %v", d2, err)
		}
	})

	t.Run("QBit", func(t *testing.T) {
		var q QBit[Float32]
		q.Dimension = 2
		q.Stride = 2
		if err := q.Scan("[1,2.5]"); err != nil {
			t.Fatalf("Scan: %v", err)
		}
		if len(q.Values) != 2 || q.Values[1].Float32 != 2.5 || q.Dimension != 2 || q.Stride != 2 {
			t.Fatalf("unexpected %+v", q)
		}
		v, _ := q.Value()
		if v != "[1,2.5]" {
			t.Fatalf("Value = %v", v)
		}
		js, _ := q.MarshalJSON()
		if string(js) != "[1,2.5]" {
			t.Fatalf("JSON = %s", js)
		}
		var q2 QBit[Float32]
		if err := q2.UnmarshalJSON(js); err != nil || len(q2.Values) != 2 {
			t.Fatalf("roundtrip: %+v %v", q2, err)
		}
	})

	t.Run("Set", func(t *testing.T) {
		var s Set[String]
		if err := s.Scan(`('a','b')`); err != nil {
			t.Fatalf("Scan: %v", err)
		}
		v, _ := s.Value()
		if v != `('a','b')` {
			t.Fatalf("Value = %v", v)
		}
		js, _ := s.MarshalJSON()
		if string(js) != `["a","b"]` {
			t.Fatalf("JSON = %s", js)
		}
		var s2 Set[String]
		if err := s2.Scan("a,b"); err != nil || len(s2.Values) != 2 {
			t.Fatalf("comma: %+v %v", s2, err)
		}
	})

	t.Run("SimpleAggregateFunction", func(t *testing.T) {
		var s SimpleAggregateFunction[Float64]
		if err := s.Scan(1.5); err != nil {
			t.Fatalf("Scan: %v", err)
		}
		v, _ := s.Value()
		if v != float64(1.5) {
			t.Fatalf("Value = %#v", v)
		}
		js, _ := s.MarshalJSON()
		if string(js) != "1.5" {
			t.Fatalf("JSON = %s", js)
		}
		var s2 SimpleAggregateFunction[Float64]
		if err := s2.UnmarshalJSON(js); err != nil || s2.Data.Float64 != 1.5 {
			t.Fatalf("roundtrip: %+v %v", s2, err)
		}
	})

	t.Run("Nested", func(t *testing.T) {
		var n Nested[Tuple2[String, UInt32]]
		if err := n.Scan(`[('a',1),('b',2)]`); err != nil {
			t.Fatalf("Scan: %v", err)
		}
		v, _ := n.Value()
		if v != `[('a',1),('b',2)]` {
			t.Fatalf("Value = %v", v)
		}
		js, _ := n.MarshalJSON()
		if string(js) != `[["a",1],["b",2]]` {
			t.Fatalf("JSON = %s", js)
		}
	})

	t.Run("Geometry", func(t *testing.T) {
		var g Geometry
		if err := g.Scan("(1,2)"); err != nil {
			t.Fatalf("Scan point: %v", err)
		}
		if g.Index != 1 || !g.Valid {
			t.Fatalf("unexpected %+v", g)
		}
		v, _ := g.Value()
		if v != "(1,2)" {
			t.Fatalf("Value = %v", v)
		}
		var poly Geometry
		if err := poly.Scan("[[(0,0),(1,0)]]"); err != nil {
			t.Fatalf("Scan polygon: %v", err)
		}
		v, _ = poly.Value()
		if v != "[[(0,0),(1,0)]]" {
			t.Fatalf("polygon Value = %v", v)
		}
		js, _ := poly.MarshalJSON()
		if string(js) != `[[{"x":0,"y":0},{"x":1,"y":0}]]` {
			t.Fatalf("polygon JSON = %s", js)
		}
	})
}

func TestErrors(t *testing.T) {
	var i8 Int8
	if err := i8.Scan(128); err == nil {
		t.Fatal("Int8 accepted 128")
	}
	var u8 UInt8
	if err := u8.Scan(-1); err == nil {
		t.Fatal("UInt8 accepted -1")
	}
	var i128 Int128
	if err := i128.Scan("170141183460469231731687303715884105728"); err == nil {
		t.Fatal("Int128 accepted out of range")
	}
	var u128 UInt128
	if err := u128.Scan("-1"); err == nil {
		t.Fatal("UInt128 accepted negative")
	}
	var d Date
	if err := d.Scan("nope"); err == nil {
		t.Fatal("Date accepted invalid text")
	}
	var tm Time
	if err := tm.Scan("1000:00:00"); err == nil {
		t.Fatal("Time accepted out of range")
	}
	var ip IPv4
	if err := ip.Scan("::1"); err == nil {
		t.Fatal("IPv4 accepted IPv6")
	}
	if _, err := ParseIPv6("192.168.1.1"); err == nil {
		t.Fatal("ParseIPv6 accepted IPv4")
	}
	var u UUID
	if err := u.Scan("bad"); err == nil {
		t.Fatal("UUID accepted invalid text")
	}
	var js JSON[map[string]any]
	if err := js.Scan("{bad"); err == nil {
		t.Fatal("JSON accepted invalid document")
	}
	var arr Array[Int32]
	if err := arr.Scan("[1,'x']"); err == nil {
		t.Fatal("Array accepted invalid element")
	}
	if err := arr.Scan("not-an-array"); err == nil {
		t.Fatal("Array accepted scalar")
	}
	var m Map[String, Int32]
	if err := m.Scan("not-a-map"); err == nil {
		t.Fatal("Map accepted scalar")
	}
	var tp Tuple2[Int32, Int32]
	if err := tp.Scan("[1]"); err == nil {
		t.Fatal("Tuple accepted wrong arity")
	}
	var v Variant2[Int32, String]
	v.Index = 9
	v.Valid = true
	if _, err := v.Value(); err == nil {
		t.Fatal("Variant accepted invalid index")
	}
}

func TestDecimalAndTimeHelpers(t *testing.T) {
	d, err := NewDecimalFromString("-123.4500")
	if err != nil || d.String() != "-123.4500" {
		t.Fatalf("decimal: %v %v", d, err)
	}
	unit, err := ParseIntervalUnit("days")
	if err != nil || unit != IntervalUnitDay || unit.TypeName() != "IntervalDay" {
		t.Fatalf("unit: %v %v", unit, err)
	}
	if got, err := ParseIntervalUnit("YEARS"); err != nil || got != IntervalUnitYear {
		t.Fatalf("year unit: %v %v", got, err)
	}
	var negTime Time
	if err := negTime.Scan("-01:02:03.5"); err != nil {
		t.Fatalf("negative time: %v", err)
	}
	if got := negTime.Duration; got != -(time.Hour + 2*time.Minute + 3*time.Second + 500*time.Millisecond) {
		t.Fatalf("duration = %v", got)
	}
}
