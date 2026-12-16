package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// Set represents a ClickHouse Set value, the right hand side of an IN
// expression.
type Set[T any] struct {
	Values []T
	Valid  bool
}

func (dst *Set[T]) Scan(src any) error {
	items, isNull, err := parseSetSource(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Set[T]{}
		return nil
	}
	values := make([]T, len(items))
	for i, item := range items {
		if err := decodeInto(item, &values[i]); err != nil {
			return fmt.Errorf("%w: element %d: %v", ErrInvalidComposite, i, err)
		}
	}
	*dst = Set[T]{Values: values, Valid: true}
	return nil
}

func parseSetSource(src any) (items []any, isNull bool, err error) {
	if s, ok := src.(string); ok {
		trimmed := strings.TrimSpace(s)
		if trimmed != "" && trimmed[0] != '(' && trimmed[0] != '[' {
			parts := strings.Split(trimmed, ",")
			out := make([]any, 0, len(parts))
			for _, p := range parts {
				out = append(out, strings.TrimSpace(p))
			}
			return out, false, nil
		}
	}
	if b, ok := src.([]byte); ok {
		return parseSetSource(string(b))
	}
	return parseListSource(src)
}

func (src Set[T]) clickHouseLiteral() (string, error) {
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
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Set[T]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Set[T]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	values := src.Values
	if values == nil {
		values = make([]T, 0)
	}
	return json.Marshal(values)
}

func (dst *Set[T]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Set[T]{}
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
	*dst = Set[T]{Values: values, Valid: true}
	return nil
}
