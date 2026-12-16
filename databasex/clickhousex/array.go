package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// Array represents a ClickHouse Array(T) value.
type Array[T any] struct {
	Values []T
	Valid  bool
}

// Nested represents a ClickHouse Nested(...) value, which is internally an
// Array of Tuples.
type Nested[T any] = Array[T]

func (dst *Array[T]) Scan(src any) error {
	items, isNull, err := parseListSource(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Array[T]{}
		return nil
	}
	values := make([]T, len(items))
	for i, item := range items {
		if err := decodeInto(item, &values[i]); err != nil {
			return fmt.Errorf("%w: element %d: %v", ErrInvalidComposite, i, err)
		}
	}
	*dst = Array[T]{Values: values, Valid: true}
	return nil
}

func (src Array[T]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, len(src.Values))
	for i, v := range src.Values {
		s, err := encodeLiteral(v)
		if err != nil {
			return "", err
		}
		parts[i] = s
	}
	return "[" + strings.Join(parts, ",") + "]", nil
}

func (src Array[T]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Array[T]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	values := src.Values
	if values == nil {
		values = make([]T, 0)
	}
	return json.Marshal(values)
}

func (dst *Array[T]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Array[T]{}
		return nil
	}
	var raws []json.RawMessage
	if err := json.Unmarshal(data, &raws); err != nil {
		return err
	}
	values := make([]T, len(raws))
	for i, raw := range raws {
		if err := decodeJSONInto(raw, &values[i]); err != nil {
			return err
		}
	}
	*dst = Array[T]{Values: values, Valid: true}
	return nil
}

func (src Array[T]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}
