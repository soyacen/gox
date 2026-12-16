package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"reflect"
)

// Dynamic represents a ClickHouse Dynamic value. T is the Go type the value is
// decoded into; use Dynamic[VariantN[...]] for a type-safe heterogeneous
// column, or Dynamic[any] when the column truly holds arbitrary values.
type Dynamic[T any] struct {
	Data  T
	Type  string
	Valid bool
}

func typeNameOfValue(v any) string {
	if v == nil {
		return "None"
	}
	if tn, ok := v.(interface{ typeName() string }); ok {
		return tn.typeName()
	}
	t := reflect.TypeOf(v)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	name := t.Name()
	if name != "" {
		return name
	}
	switch t.Kind() {
	case reflect.Slice, reflect.Array:
		return "Array"
	case reflect.Map:
		return "Map"
	default:
		return t.String()
	}
}

func (dst *Dynamic[T]) Scan(src any) error {
	if src == nil {
		*dst = Dynamic[T]{}
		return nil
	}
	var v T
	if err := decodeInto(src, &v); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidComposite, err)
	}
	*dst = Dynamic[T]{Data: v, Type: typeNameOfValue(v), Valid: true}
	return nil
}

func (dst *Dynamic[T]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Dynamic[T]{}
		return nil
	}
	var v T
	if err := decodeJSONInto(data, &v); err != nil {
		return err
	}
	*dst = Dynamic[T]{Data: v, Type: typeNameOfValue(v), Valid: true}
	return nil
}

func (src Dynamic[T]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.Data)
}

func (src Dynamic[T]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return encodeDriverValue(src.Data)
}

func (src Dynamic[T]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return encodeLiteral(src.Data)
}

func (src Dynamic[T]) keyString() string {
	if !src.Valid {
		return "null"
	}
	return keyStringOf(src.Data)
}
