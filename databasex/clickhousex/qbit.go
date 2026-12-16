package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// QBit represents a ClickHouse QBit(element_type, dimension[, stride]) value.
// The generic parameter selects the element type (Int8, BFloat16, Float32 or
// Float64). Dimension and Stride are optional metadata because the Go value
// does not receive column type parameters from database/sql.
type QBit[T any] struct {
	Values    []T
	Dimension int
	Stride    int
	Valid     bool
}

func (dst *QBit[T]) Scan(src any) error {
	items, isNull, err := parseListSource(src)
	if err != nil {
		return err
	}
	dimension, stride := dst.Dimension, dst.Stride
	if isNull {
		*dst = QBit[T]{Dimension: dimension, Stride: stride}
		return nil
	}
	values := make([]T, len(items))
	for i, item := range items {
		if err := decodeInto(item, &values[i]); err != nil {
			return fmt.Errorf("%w: element %d: %v", ErrInvalidComposite, i, err)
		}
	}
	*dst = QBit[T]{Values: values, Dimension: dimension, Stride: stride, Valid: true}
	return nil
}

func (src QBit[T]) clickHouseLiteral() (string, error) {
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

func (src QBit[T]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src QBit[T]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	values := src.Values
	if values == nil {
		values = make([]T, 0)
	}
	return json.Marshal(values)
}

func (dst *QBit[T]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		dimension, stride := dst.Dimension, dst.Stride
		*dst = QBit[T]{Dimension: dimension, Stride: stride}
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
	dimension, stride := dst.Dimension, dst.Stride
	*dst = QBit[T]{Values: values, Dimension: dimension, Stride: stride, Valid: true}
	return nil
}
