package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// AggregateFunction represents a ClickHouse AggregateFunction state. The state
// is an opaque ClickHouse binary representation; Function optionally records
// the aggregate function name and arguments.
type AggregateFunction struct {
	Bytes    []byte
	Function string
	Valid    bool
}

func (dst *AggregateFunction) Scan(src any) error {
	if src == nil {
		*dst = AggregateFunction{}
		return nil
	}
	b, isNull, err := coerceBytes(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = AggregateFunction{}
		return nil
	}
	*dst = AggregateFunction{Bytes: b, Valid: true}
	return nil
}

func (src AggregateFunction) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	b := make([]byte, len(src.Bytes))
	copy(b, src.Bytes)
	return b, nil
}

func (src AggregateFunction) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.Bytes)
}

func (dst *AggregateFunction) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = AggregateFunction{}
		return nil
	}
	var b []byte
	if err := json.Unmarshal(data, &b); err != nil {
		return err
	}
	*dst = AggregateFunction{Bytes: b, Valid: true}
	return nil
}

func (src AggregateFunction) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return quoteLiteral(string(src.Bytes)), nil
}

func (src AggregateFunction) keyString() string {
	if !src.Valid {
		return "null"
	}
	return fmt.Sprintf("%x", src.Bytes)
}

// SimpleAggregateFunction represents a ClickHouse SimpleAggregateFunction value.
// It delegates scanning, encoding and JSON to its underlying type T.
type SimpleAggregateFunction[T any] struct {
	Data  T
	Valid bool
}

func (dst *SimpleAggregateFunction[T]) Scan(src any) error {
	if src == nil {
		*dst = SimpleAggregateFunction[T]{}
		return nil
	}
	var v T
	if err := decodeInto(src, &v); err != nil {
		return err
	}
	*dst = SimpleAggregateFunction[T]{Data: v, Valid: true}
	return nil
}

func (src SimpleAggregateFunction[T]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return encodeDriverValue(src.Data)
}

func (src SimpleAggregateFunction[T]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.Data)
}

func (dst *SimpleAggregateFunction[T]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = SimpleAggregateFunction[T]{}
		return nil
	}
	var v T
	if err := decodeJSONInto(data, &v); err != nil {
		return err
	}
	*dst = SimpleAggregateFunction[T]{Data: v, Valid: true}
	return nil
}

func (src SimpleAggregateFunction[T]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return encodeLiteral(src.Data)
}

func (src SimpleAggregateFunction[T]) keyString() string {
	if !src.Valid {
		return "null"
	}
	return keyStringOf(src.Data)
}
