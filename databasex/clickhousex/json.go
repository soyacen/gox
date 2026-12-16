package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// JSON represents a ClickHouse JSON value decoded into T. Use a Go struct for
// typed paths, map[string]any for arbitrary objects, or json.RawMessage to
// preserve the raw document.
type JSON[T any] struct {
	Data  T
	Valid bool
}

func (dst *JSON[T]) Scan(src any) error {
	if src == nil {
		*dst = JSON[T]{}
		return nil
	}
	var data []byte
	switch v := src.(type) {
	case string:
		data = []byte(v)
	case []byte:
		data = cloneBytes(v)
	case rawBare:
		data = []byte(v)
	default:
		b, err := rawToJSON(src)
		if err != nil {
			return cannotScan(src, (*JSON[T])(nil))
		}
		data = b
	}
	if !json.Valid(data) {
		return fmt.Errorf("%w: invalid JSON document", ErrInvalidJSON)
	}
	var val T
	if err := json.Unmarshal(data, &val); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidJSON, err)
	}
	*dst = JSON[T]{Data: val, Valid: true}
	return nil
}

func (src JSON[T]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.Data)
}

func (dst *JSON[T]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = JSON[T]{}
		return nil
	}
	var val T
	if err := json.Unmarshal(data, &val); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidJSON, err)
	}
	*dst = JSON[T]{Data: val, Valid: true}
	return nil
}

func (src JSON[T]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	b, err := json.Marshal(src.Data)
	if err != nil {
		return nil, err
	}
	if !json.Valid(b) {
		return nil, fmt.Errorf("%w: invalid JSON document", ErrInvalidJSON)
	}
	return b, nil
}

func (src JSON[T]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	b, err := json.Marshal(src.Data)
	if err != nil {
		return "", err
	}
	return quoteLiteral(string(b)), nil
}

func (src JSON[T]) keyString() string {
	if !src.Valid {
		return "null"
	}
	b, err := json.Marshal(src.Data)
	if err != nil {
		return ""
	}
	return string(b)
}
