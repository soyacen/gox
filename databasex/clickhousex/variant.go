package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// Variant1 represents a ClickHouse Variant with 1 alternative type.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant1[T1 any] struct {
	V1    T1
	Index int
	Valid bool
}

func (dst *Variant1[T1]) Scan(src any) error {
	if src == nil {
		*dst = Variant1[T1]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant1[T1]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant1[T1])(nil))
}

func (src Variant1[T1]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	default:
		return "", fmt.Errorf("%w: invalid Variant1 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant1[T1]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	default:
		return nil, fmt.Errorf("%w: invalid Variant1 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant1[T1]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	default:
		return nil, fmt.Errorf("%w: invalid Variant1 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant1[T1]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant1[T1]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant1[T1]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant1 alternative", ErrInvalidComposite)
}

func (src Variant1[T1]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant2 represents a ClickHouse Variant with 2 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant2[T1, T2 any] struct {
	V1    T1
	V2    T2
	Index int
	Valid bool
}

func (dst *Variant2[T1, T2]) Scan(src any) error {
	if src == nil {
		*dst = Variant2[T1, T2]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant2[T1, T2]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant2[T1, T2]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant2[T1, T2])(nil))
}

func (src Variant2[T1, T2]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	default:
		return "", fmt.Errorf("%w: invalid Variant2 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant2[T1, T2]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	default:
		return nil, fmt.Errorf("%w: invalid Variant2 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant2[T1, T2]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	default:
		return nil, fmt.Errorf("%w: invalid Variant2 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant2[T1, T2]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant2[T1, T2]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant2[T1, T2]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant2[T1, T2]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant2 alternative", ErrInvalidComposite)
}

func (src Variant2[T1, T2]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant3 represents a ClickHouse Variant with 3 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant3[T1, T2, T3 any] struct {
	V1    T1
	V2    T2
	V3    T3
	Index int
	Valid bool
}

func (dst *Variant3[T1, T2, T3]) Scan(src any) error {
	if src == nil {
		*dst = Variant3[T1, T2, T3]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant3[T1, T2, T3]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant3[T1, T2, T3]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant3[T1, T2, T3]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant3[T1, T2, T3])(nil))
}

func (src Variant3[T1, T2, T3]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	case 3:
		return encodeLiteral(src.V3)
	default:
		return "", fmt.Errorf("%w: invalid Variant3 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant3[T1, T2, T3]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	case 3:
		return encodeDriverValue(src.V3)
	default:
		return nil, fmt.Errorf("%w: invalid Variant3 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant3[T1, T2, T3]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	case 3:
		return json.Marshal(src.V3)
	default:
		return nil, fmt.Errorf("%w: invalid Variant3 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant3[T1, T2, T3]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant3[T1, T2, T3]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant3[T1, T2, T3]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant3[T1, T2, T3]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant3[T1, T2, T3]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant3 alternative", ErrInvalidComposite)
}

func (src Variant3[T1, T2, T3]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant4 represents a ClickHouse Variant with 4 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant4[T1, T2, T3, T4 any] struct {
	V1    T1
	V2    T2
	V3    T3
	V4    T4
	Index int
	Valid bool
}

func (dst *Variant4[T1, T2, T3, T4]) Scan(src any) error {
	if src == nil {
		*dst = Variant4[T1, T2, T3, T4]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant4[T1, T2, T3, T4]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant4[T1, T2, T3, T4]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant4[T1, T2, T3, T4]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant4[T1, T2, T3, T4]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant4[T1, T2, T3, T4])(nil))
}

func (src Variant4[T1, T2, T3, T4]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	case 3:
		return encodeLiteral(src.V3)
	case 4:
		return encodeLiteral(src.V4)
	default:
		return "", fmt.Errorf("%w: invalid Variant4 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant4[T1, T2, T3, T4]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	case 3:
		return encodeDriverValue(src.V3)
	case 4:
		return encodeDriverValue(src.V4)
	default:
		return nil, fmt.Errorf("%w: invalid Variant4 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant4[T1, T2, T3, T4]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	case 3:
		return json.Marshal(src.V3)
	case 4:
		return json.Marshal(src.V4)
	default:
		return nil, fmt.Errorf("%w: invalid Variant4 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant4[T1, T2, T3, T4]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant4[T1, T2, T3, T4]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant4[T1, T2, T3, T4]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant4[T1, T2, T3, T4]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant4[T1, T2, T3, T4]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant4[T1, T2, T3, T4]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant4 alternative", ErrInvalidComposite)
}

func (src Variant4[T1, T2, T3, T4]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant5 represents a ClickHouse Variant with 5 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant5[T1, T2, T3, T4, T5 any] struct {
	V1    T1
	V2    T2
	V3    T3
	V4    T4
	V5    T5
	Index int
	Valid bool
}

func (dst *Variant5[T1, T2, T3, T4, T5]) Scan(src any) error {
	if src == nil {
		*dst = Variant5[T1, T2, T3, T4, T5]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant5[T1, T2, T3, T4, T5]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant5[T1, T2, T3, T4, T5]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant5[T1, T2, T3, T4, T5]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant5[T1, T2, T3, T4, T5]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant5[T1, T2, T3, T4, T5]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant5[T1, T2, T3, T4, T5])(nil))
}

func (src Variant5[T1, T2, T3, T4, T5]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	case 3:
		return encodeLiteral(src.V3)
	case 4:
		return encodeLiteral(src.V4)
	case 5:
		return encodeLiteral(src.V5)
	default:
		return "", fmt.Errorf("%w: invalid Variant5 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant5[T1, T2, T3, T4, T5]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	case 3:
		return encodeDriverValue(src.V3)
	case 4:
		return encodeDriverValue(src.V4)
	case 5:
		return encodeDriverValue(src.V5)
	default:
		return nil, fmt.Errorf("%w: invalid Variant5 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant5[T1, T2, T3, T4, T5]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	case 3:
		return json.Marshal(src.V3)
	case 4:
		return json.Marshal(src.V4)
	case 5:
		return json.Marshal(src.V5)
	default:
		return nil, fmt.Errorf("%w: invalid Variant5 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant5[T1, T2, T3, T4, T5]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant5[T1, T2, T3, T4, T5]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant5[T1, T2, T3, T4, T5]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant5[T1, T2, T3, T4, T5]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant5[T1, T2, T3, T4, T5]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant5[T1, T2, T3, T4, T5]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant5[T1, T2, T3, T4, T5]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant5 alternative", ErrInvalidComposite)
}

func (src Variant5[T1, T2, T3, T4, T5]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant6 represents a ClickHouse Variant with 6 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant6[T1, T2, T3, T4, T5, T6 any] struct {
	V1    T1
	V2    T2
	V3    T3
	V4    T4
	V5    T5
	V6    T6
	Index int
	Valid bool
}

func (dst *Variant6[T1, T2, T3, T4, T5, T6]) Scan(src any) error {
	if src == nil {
		*dst = Variant6[T1, T2, T3, T4, T5, T6]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant6[T1, T2, T3, T4, T5, T6]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant6[T1, T2, T3, T4, T5, T6]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant6[T1, T2, T3, T4, T5, T6]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant6[T1, T2, T3, T4, T5, T6]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant6[T1, T2, T3, T4, T5, T6]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant6[T1, T2, T3, T4, T5, T6]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant6[T1, T2, T3, T4, T5, T6])(nil))
}

func (src Variant6[T1, T2, T3, T4, T5, T6]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	case 3:
		return encodeLiteral(src.V3)
	case 4:
		return encodeLiteral(src.V4)
	case 5:
		return encodeLiteral(src.V5)
	case 6:
		return encodeLiteral(src.V6)
	default:
		return "", fmt.Errorf("%w: invalid Variant6 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant6[T1, T2, T3, T4, T5, T6]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	case 3:
		return encodeDriverValue(src.V3)
	case 4:
		return encodeDriverValue(src.V4)
	case 5:
		return encodeDriverValue(src.V5)
	case 6:
		return encodeDriverValue(src.V6)
	default:
		return nil, fmt.Errorf("%w: invalid Variant6 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant6[T1, T2, T3, T4, T5, T6]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	case 3:
		return json.Marshal(src.V3)
	case 4:
		return json.Marshal(src.V4)
	case 5:
		return json.Marshal(src.V5)
	case 6:
		return json.Marshal(src.V6)
	default:
		return nil, fmt.Errorf("%w: invalid Variant6 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant6[T1, T2, T3, T4, T5, T6]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant6[T1, T2, T3, T4, T5, T6]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant6[T1, T2, T3, T4, T5, T6]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant6[T1, T2, T3, T4, T5, T6]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant6[T1, T2, T3, T4, T5, T6]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant6[T1, T2, T3, T4, T5, T6]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant6[T1, T2, T3, T4, T5, T6]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant6[T1, T2, T3, T4, T5, T6]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant6 alternative", ErrInvalidComposite)
}

func (src Variant6[T1, T2, T3, T4, T5, T6]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant7 represents a ClickHouse Variant with 7 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant7[T1, T2, T3, T4, T5, T6, T7 any] struct {
	V1    T1
	V2    T2
	V3    T3
	V4    T4
	V5    T5
	V6    T6
	V7    T7
	Index int
	Valid bool
}

func (dst *Variant7[T1, T2, T3, T4, T5, T6, T7]) Scan(src any) error {
	if src == nil {
		*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant7[T1, T2, T3, T4, T5, T6, T7])(nil))
}

func (src Variant7[T1, T2, T3, T4, T5, T6, T7]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	case 3:
		return encodeLiteral(src.V3)
	case 4:
		return encodeLiteral(src.V4)
	case 5:
		return encodeLiteral(src.V5)
	case 6:
		return encodeLiteral(src.V6)
	case 7:
		return encodeLiteral(src.V7)
	default:
		return "", fmt.Errorf("%w: invalid Variant7 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant7[T1, T2, T3, T4, T5, T6, T7]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	case 3:
		return encodeDriverValue(src.V3)
	case 4:
		return encodeDriverValue(src.V4)
	case 5:
		return encodeDriverValue(src.V5)
	case 6:
		return encodeDriverValue(src.V6)
	case 7:
		return encodeDriverValue(src.V7)
	default:
		return nil, fmt.Errorf("%w: invalid Variant7 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant7[T1, T2, T3, T4, T5, T6, T7]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	case 3:
		return json.Marshal(src.V3)
	case 4:
		return json.Marshal(src.V4)
	case 5:
		return json.Marshal(src.V5)
	case 6:
		return json.Marshal(src.V6)
	case 7:
		return json.Marshal(src.V7)
	default:
		return nil, fmt.Errorf("%w: invalid Variant7 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant7[T1, T2, T3, T4, T5, T6, T7]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant7[T1, T2, T3, T4, T5, T6, T7]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant7 alternative", ErrInvalidComposite)
}

func (src Variant7[T1, T2, T3, T4, T5, T6, T7]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant8 represents a ClickHouse Variant with 8 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant8[T1, T2, T3, T4, T5, T6, T7, T8 any] struct {
	V1    T1
	V2    T2
	V3    T3
	V4    T4
	V5    T5
	V6    T6
	V7    T7
	V8    T8
	Index int
	Valid bool
}

func (dst *Variant8[T1, T2, T3, T4, T5, T6, T7, T8]) Scan(src any) error {
	if src == nil {
		*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant8[T1, T2, T3, T4, T5, T6, T7, T8])(nil))
}

func (src Variant8[T1, T2, T3, T4, T5, T6, T7, T8]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	case 3:
		return encodeLiteral(src.V3)
	case 4:
		return encodeLiteral(src.V4)
	case 5:
		return encodeLiteral(src.V5)
	case 6:
		return encodeLiteral(src.V6)
	case 7:
		return encodeLiteral(src.V7)
	case 8:
		return encodeLiteral(src.V8)
	default:
		return "", fmt.Errorf("%w: invalid Variant8 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant8[T1, T2, T3, T4, T5, T6, T7, T8]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	case 3:
		return encodeDriverValue(src.V3)
	case 4:
		return encodeDriverValue(src.V4)
	case 5:
		return encodeDriverValue(src.V5)
	case 6:
		return encodeDriverValue(src.V6)
	case 7:
		return encodeDriverValue(src.V7)
	case 8:
		return encodeDriverValue(src.V8)
	default:
		return nil, fmt.Errorf("%w: invalid Variant8 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant8[T1, T2, T3, T4, T5, T6, T7, T8]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	case 3:
		return json.Marshal(src.V3)
	case 4:
		return json.Marshal(src.V4)
	case 5:
		return json.Marshal(src.V5)
	case 6:
		return json.Marshal(src.V6)
	case 7:
		return json.Marshal(src.V7)
	case 8:
		return json.Marshal(src.V8)
	default:
		return nil, fmt.Errorf("%w: invalid Variant8 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant8[T1, T2, T3, T4, T5, T6, T7, T8]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant8[T1, T2, T3, T4, T5, T6, T7, T8]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant8 alternative", ErrInvalidComposite)
}

func (src Variant8[T1, T2, T3, T4, T5, T6, T7, T8]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant9 represents a ClickHouse Variant with 9 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9 any] struct {
	V1    T1
	V2    T2
	V3    T3
	V4    T4
	V5    T5
	V6    T6
	V7    T7
	V8    T8
	V9    T9
	Index int
	Valid bool
}

func (dst *Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) Scan(src any) error {
	if src == nil {
		*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9])(nil))
}

func (src Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	case 3:
		return encodeLiteral(src.V3)
	case 4:
		return encodeLiteral(src.V4)
	case 5:
		return encodeLiteral(src.V5)
	case 6:
		return encodeLiteral(src.V6)
	case 7:
		return encodeLiteral(src.V7)
	case 8:
		return encodeLiteral(src.V8)
	case 9:
		return encodeLiteral(src.V9)
	default:
		return "", fmt.Errorf("%w: invalid Variant9 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	case 3:
		return encodeDriverValue(src.V3)
	case 4:
		return encodeDriverValue(src.V4)
	case 5:
		return encodeDriverValue(src.V5)
	case 6:
		return encodeDriverValue(src.V6)
	case 7:
		return encodeDriverValue(src.V7)
	case 8:
		return encodeDriverValue(src.V8)
	case 9:
		return encodeDriverValue(src.V9)
	default:
		return nil, fmt.Errorf("%w: invalid Variant9 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	case 3:
		return json.Marshal(src.V3)
	case 4:
		return json.Marshal(src.V4)
	case 5:
		return json.Marshal(src.V5)
	case 6:
		return json.Marshal(src.V6)
	case 7:
		return json.Marshal(src.V7)
	case 8:
		return json.Marshal(src.V8)
	case 9:
		return json.Marshal(src.V9)
	default:
		return nil, fmt.Errorf("%w: invalid Variant9 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant9 alternative", ErrInvalidComposite)
}

func (src Variant9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant10 represents a ClickHouse Variant with 10 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10 any] struct {
	V1    T1
	V2    T2
	V3    T3
	V4    T4
	V5    T5
	V6    T6
	V7    T7
	V8    T8
	V9    T9
	V10   T10
	Index int
	Valid bool
}

func (dst *Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]) Scan(src any) error {
	if src == nil {
		*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	{
		var v T10
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V10: v, Index: 10, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10])(nil))
}

func (src Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	case 3:
		return encodeLiteral(src.V3)
	case 4:
		return encodeLiteral(src.V4)
	case 5:
		return encodeLiteral(src.V5)
	case 6:
		return encodeLiteral(src.V6)
	case 7:
		return encodeLiteral(src.V7)
	case 8:
		return encodeLiteral(src.V8)
	case 9:
		return encodeLiteral(src.V9)
	case 10:
		return encodeLiteral(src.V10)
	default:
		return "", fmt.Errorf("%w: invalid Variant10 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	case 3:
		return encodeDriverValue(src.V3)
	case 4:
		return encodeDriverValue(src.V4)
	case 5:
		return encodeDriverValue(src.V5)
	case 6:
		return encodeDriverValue(src.V6)
	case 7:
		return encodeDriverValue(src.V7)
	case 8:
		return encodeDriverValue(src.V8)
	case 9:
		return encodeDriverValue(src.V9)
	case 10:
		return encodeDriverValue(src.V10)
	default:
		return nil, fmt.Errorf("%w: invalid Variant10 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	case 3:
		return json.Marshal(src.V3)
	case 4:
		return json.Marshal(src.V4)
	case 5:
		return json.Marshal(src.V5)
	case 6:
		return json.Marshal(src.V6)
	case 7:
		return json.Marshal(src.V7)
	case 8:
		return json.Marshal(src.V8)
	case 9:
		return json.Marshal(src.V9)
	case 10:
		return json.Marshal(src.V10)
	default:
		return nil, fmt.Errorf("%w: invalid Variant10 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	{
		var v T10
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{V10: v, Index: 10, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant10 alternative", ErrInvalidComposite)
}

func (src Variant10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant11 represents a ClickHouse Variant with 11 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11 any] struct {
	V1    T1
	V2    T2
	V3    T3
	V4    T4
	V5    T5
	V6    T6
	V7    T7
	V8    T8
	V9    T9
	V10   T10
	V11   T11
	Index int
	Valid bool
}

func (dst *Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]) Scan(src any) error {
	if src == nil {
		*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	{
		var v T10
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V10: v, Index: 10, Valid: true}
			return nil
		}
	}
	{
		var v T11
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V11: v, Index: 11, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11])(nil))
}

func (src Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	case 3:
		return encodeLiteral(src.V3)
	case 4:
		return encodeLiteral(src.V4)
	case 5:
		return encodeLiteral(src.V5)
	case 6:
		return encodeLiteral(src.V6)
	case 7:
		return encodeLiteral(src.V7)
	case 8:
		return encodeLiteral(src.V8)
	case 9:
		return encodeLiteral(src.V9)
	case 10:
		return encodeLiteral(src.V10)
	case 11:
		return encodeLiteral(src.V11)
	default:
		return "", fmt.Errorf("%w: invalid Variant11 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	case 3:
		return encodeDriverValue(src.V3)
	case 4:
		return encodeDriverValue(src.V4)
	case 5:
		return encodeDriverValue(src.V5)
	case 6:
		return encodeDriverValue(src.V6)
	case 7:
		return encodeDriverValue(src.V7)
	case 8:
		return encodeDriverValue(src.V8)
	case 9:
		return encodeDriverValue(src.V9)
	case 10:
		return encodeDriverValue(src.V10)
	case 11:
		return encodeDriverValue(src.V11)
	default:
		return nil, fmt.Errorf("%w: invalid Variant11 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	case 3:
		return json.Marshal(src.V3)
	case 4:
		return json.Marshal(src.V4)
	case 5:
		return json.Marshal(src.V5)
	case 6:
		return json.Marshal(src.V6)
	case 7:
		return json.Marshal(src.V7)
	case 8:
		return json.Marshal(src.V8)
	case 9:
		return json.Marshal(src.V9)
	case 10:
		return json.Marshal(src.V10)
	case 11:
		return json.Marshal(src.V11)
	default:
		return nil, fmt.Errorf("%w: invalid Variant11 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	{
		var v T10
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V10: v, Index: 10, Valid: true}
			return nil
		}
	}
	{
		var v T11
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{V11: v, Index: 11, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant11 alternative", ErrInvalidComposite)
}

func (src Variant11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant12 represents a ClickHouse Variant with 12 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12 any] struct {
	V1    T1
	V2    T2
	V3    T3
	V4    T4
	V5    T5
	V6    T6
	V7    T7
	V8    T8
	V9    T9
	V10   T10
	V11   T11
	V12   T12
	Index int
	Valid bool
}

func (dst *Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]) Scan(src any) error {
	if src == nil {
		*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	{
		var v T10
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V10: v, Index: 10, Valid: true}
			return nil
		}
	}
	{
		var v T11
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V11: v, Index: 11, Valid: true}
			return nil
		}
	}
	{
		var v T12
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V12: v, Index: 12, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12])(nil))
}

func (src Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	case 3:
		return encodeLiteral(src.V3)
	case 4:
		return encodeLiteral(src.V4)
	case 5:
		return encodeLiteral(src.V5)
	case 6:
		return encodeLiteral(src.V6)
	case 7:
		return encodeLiteral(src.V7)
	case 8:
		return encodeLiteral(src.V8)
	case 9:
		return encodeLiteral(src.V9)
	case 10:
		return encodeLiteral(src.V10)
	case 11:
		return encodeLiteral(src.V11)
	case 12:
		return encodeLiteral(src.V12)
	default:
		return "", fmt.Errorf("%w: invalid Variant12 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	case 3:
		return encodeDriverValue(src.V3)
	case 4:
		return encodeDriverValue(src.V4)
	case 5:
		return encodeDriverValue(src.V5)
	case 6:
		return encodeDriverValue(src.V6)
	case 7:
		return encodeDriverValue(src.V7)
	case 8:
		return encodeDriverValue(src.V8)
	case 9:
		return encodeDriverValue(src.V9)
	case 10:
		return encodeDriverValue(src.V10)
	case 11:
		return encodeDriverValue(src.V11)
	case 12:
		return encodeDriverValue(src.V12)
	default:
		return nil, fmt.Errorf("%w: invalid Variant12 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	case 3:
		return json.Marshal(src.V3)
	case 4:
		return json.Marshal(src.V4)
	case 5:
		return json.Marshal(src.V5)
	case 6:
		return json.Marshal(src.V6)
	case 7:
		return json.Marshal(src.V7)
	case 8:
		return json.Marshal(src.V8)
	case 9:
		return json.Marshal(src.V9)
	case 10:
		return json.Marshal(src.V10)
	case 11:
		return json.Marshal(src.V11)
	case 12:
		return json.Marshal(src.V12)
	default:
		return nil, fmt.Errorf("%w: invalid Variant12 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	{
		var v T10
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V10: v, Index: 10, Valid: true}
			return nil
		}
	}
	{
		var v T11
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V11: v, Index: 11, Valid: true}
			return nil
		}
	}
	{
		var v T12
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{V12: v, Index: 12, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant12 alternative", ErrInvalidComposite)
}

func (src Variant12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant13 represents a ClickHouse Variant with 13 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13 any] struct {
	V1    T1
	V2    T2
	V3    T3
	V4    T4
	V5    T5
	V6    T6
	V7    T7
	V8    T8
	V9    T9
	V10   T10
	V11   T11
	V12   T12
	V13   T13
	Index int
	Valid bool
}

func (dst *Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]) Scan(src any) error {
	if src == nil {
		*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	{
		var v T10
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V10: v, Index: 10, Valid: true}
			return nil
		}
	}
	{
		var v T11
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V11: v, Index: 11, Valid: true}
			return nil
		}
	}
	{
		var v T12
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V12: v, Index: 12, Valid: true}
			return nil
		}
	}
	{
		var v T13
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V13: v, Index: 13, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13])(nil))
}

func (src Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	case 3:
		return encodeLiteral(src.V3)
	case 4:
		return encodeLiteral(src.V4)
	case 5:
		return encodeLiteral(src.V5)
	case 6:
		return encodeLiteral(src.V6)
	case 7:
		return encodeLiteral(src.V7)
	case 8:
		return encodeLiteral(src.V8)
	case 9:
		return encodeLiteral(src.V9)
	case 10:
		return encodeLiteral(src.V10)
	case 11:
		return encodeLiteral(src.V11)
	case 12:
		return encodeLiteral(src.V12)
	case 13:
		return encodeLiteral(src.V13)
	default:
		return "", fmt.Errorf("%w: invalid Variant13 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	case 3:
		return encodeDriverValue(src.V3)
	case 4:
		return encodeDriverValue(src.V4)
	case 5:
		return encodeDriverValue(src.V5)
	case 6:
		return encodeDriverValue(src.V6)
	case 7:
		return encodeDriverValue(src.V7)
	case 8:
		return encodeDriverValue(src.V8)
	case 9:
		return encodeDriverValue(src.V9)
	case 10:
		return encodeDriverValue(src.V10)
	case 11:
		return encodeDriverValue(src.V11)
	case 12:
		return encodeDriverValue(src.V12)
	case 13:
		return encodeDriverValue(src.V13)
	default:
		return nil, fmt.Errorf("%w: invalid Variant13 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	case 3:
		return json.Marshal(src.V3)
	case 4:
		return json.Marshal(src.V4)
	case 5:
		return json.Marshal(src.V5)
	case 6:
		return json.Marshal(src.V6)
	case 7:
		return json.Marshal(src.V7)
	case 8:
		return json.Marshal(src.V8)
	case 9:
		return json.Marshal(src.V9)
	case 10:
		return json.Marshal(src.V10)
	case 11:
		return json.Marshal(src.V11)
	case 12:
		return json.Marshal(src.V12)
	case 13:
		return json.Marshal(src.V13)
	default:
		return nil, fmt.Errorf("%w: invalid Variant13 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	{
		var v T10
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V10: v, Index: 10, Valid: true}
			return nil
		}
	}
	{
		var v T11
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V11: v, Index: 11, Valid: true}
			return nil
		}
	}
	{
		var v T12
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V12: v, Index: 12, Valid: true}
			return nil
		}
	}
	{
		var v T13
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{V13: v, Index: 13, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant13 alternative", ErrInvalidComposite)
}

func (src Variant13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant14 represents a ClickHouse Variant with 14 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14 any] struct {
	V1    T1
	V2    T2
	V3    T3
	V4    T4
	V5    T5
	V6    T6
	V7    T7
	V8    T8
	V9    T9
	V10   T10
	V11   T11
	V12   T12
	V13   T13
	V14   T14
	Index int
	Valid bool
}

func (dst *Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]) Scan(src any) error {
	if src == nil {
		*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	{
		var v T10
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V10: v, Index: 10, Valid: true}
			return nil
		}
	}
	{
		var v T11
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V11: v, Index: 11, Valid: true}
			return nil
		}
	}
	{
		var v T12
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V12: v, Index: 12, Valid: true}
			return nil
		}
	}
	{
		var v T13
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V13: v, Index: 13, Valid: true}
			return nil
		}
	}
	{
		var v T14
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V14: v, Index: 14, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14])(nil))
}

func (src Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	case 3:
		return encodeLiteral(src.V3)
	case 4:
		return encodeLiteral(src.V4)
	case 5:
		return encodeLiteral(src.V5)
	case 6:
		return encodeLiteral(src.V6)
	case 7:
		return encodeLiteral(src.V7)
	case 8:
		return encodeLiteral(src.V8)
	case 9:
		return encodeLiteral(src.V9)
	case 10:
		return encodeLiteral(src.V10)
	case 11:
		return encodeLiteral(src.V11)
	case 12:
		return encodeLiteral(src.V12)
	case 13:
		return encodeLiteral(src.V13)
	case 14:
		return encodeLiteral(src.V14)
	default:
		return "", fmt.Errorf("%w: invalid Variant14 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	case 3:
		return encodeDriverValue(src.V3)
	case 4:
		return encodeDriverValue(src.V4)
	case 5:
		return encodeDriverValue(src.V5)
	case 6:
		return encodeDriverValue(src.V6)
	case 7:
		return encodeDriverValue(src.V7)
	case 8:
		return encodeDriverValue(src.V8)
	case 9:
		return encodeDriverValue(src.V9)
	case 10:
		return encodeDriverValue(src.V10)
	case 11:
		return encodeDriverValue(src.V11)
	case 12:
		return encodeDriverValue(src.V12)
	case 13:
		return encodeDriverValue(src.V13)
	case 14:
		return encodeDriverValue(src.V14)
	default:
		return nil, fmt.Errorf("%w: invalid Variant14 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	case 3:
		return json.Marshal(src.V3)
	case 4:
		return json.Marshal(src.V4)
	case 5:
		return json.Marshal(src.V5)
	case 6:
		return json.Marshal(src.V6)
	case 7:
		return json.Marshal(src.V7)
	case 8:
		return json.Marshal(src.V8)
	case 9:
		return json.Marshal(src.V9)
	case 10:
		return json.Marshal(src.V10)
	case 11:
		return json.Marshal(src.V11)
	case 12:
		return json.Marshal(src.V12)
	case 13:
		return json.Marshal(src.V13)
	case 14:
		return json.Marshal(src.V14)
	default:
		return nil, fmt.Errorf("%w: invalid Variant14 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	{
		var v T10
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V10: v, Index: 10, Valid: true}
			return nil
		}
	}
	{
		var v T11
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V11: v, Index: 11, Valid: true}
			return nil
		}
	}
	{
		var v T12
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V12: v, Index: 12, Valid: true}
			return nil
		}
	}
	{
		var v T13
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V13: v, Index: 13, Valid: true}
			return nil
		}
	}
	{
		var v T14
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{V14: v, Index: 14, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant14 alternative", ErrInvalidComposite)
}

func (src Variant14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant15 represents a ClickHouse Variant with 15 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15 any] struct {
	V1    T1
	V2    T2
	V3    T3
	V4    T4
	V5    T5
	V6    T6
	V7    T7
	V8    T8
	V9    T9
	V10   T10
	V11   T11
	V12   T12
	V13   T13
	V14   T14
	V15   T15
	Index int
	Valid bool
}

func (dst *Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]) Scan(src any) error {
	if src == nil {
		*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	{
		var v T10
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V10: v, Index: 10, Valid: true}
			return nil
		}
	}
	{
		var v T11
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V11: v, Index: 11, Valid: true}
			return nil
		}
	}
	{
		var v T12
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V12: v, Index: 12, Valid: true}
			return nil
		}
	}
	{
		var v T13
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V13: v, Index: 13, Valid: true}
			return nil
		}
	}
	{
		var v T14
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V14: v, Index: 14, Valid: true}
			return nil
		}
	}
	{
		var v T15
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V15: v, Index: 15, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15])(nil))
}

func (src Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	case 3:
		return encodeLiteral(src.V3)
	case 4:
		return encodeLiteral(src.V4)
	case 5:
		return encodeLiteral(src.V5)
	case 6:
		return encodeLiteral(src.V6)
	case 7:
		return encodeLiteral(src.V7)
	case 8:
		return encodeLiteral(src.V8)
	case 9:
		return encodeLiteral(src.V9)
	case 10:
		return encodeLiteral(src.V10)
	case 11:
		return encodeLiteral(src.V11)
	case 12:
		return encodeLiteral(src.V12)
	case 13:
		return encodeLiteral(src.V13)
	case 14:
		return encodeLiteral(src.V14)
	case 15:
		return encodeLiteral(src.V15)
	default:
		return "", fmt.Errorf("%w: invalid Variant15 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	case 3:
		return encodeDriverValue(src.V3)
	case 4:
		return encodeDriverValue(src.V4)
	case 5:
		return encodeDriverValue(src.V5)
	case 6:
		return encodeDriverValue(src.V6)
	case 7:
		return encodeDriverValue(src.V7)
	case 8:
		return encodeDriverValue(src.V8)
	case 9:
		return encodeDriverValue(src.V9)
	case 10:
		return encodeDriverValue(src.V10)
	case 11:
		return encodeDriverValue(src.V11)
	case 12:
		return encodeDriverValue(src.V12)
	case 13:
		return encodeDriverValue(src.V13)
	case 14:
		return encodeDriverValue(src.V14)
	case 15:
		return encodeDriverValue(src.V15)
	default:
		return nil, fmt.Errorf("%w: invalid Variant15 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	case 3:
		return json.Marshal(src.V3)
	case 4:
		return json.Marshal(src.V4)
	case 5:
		return json.Marshal(src.V5)
	case 6:
		return json.Marshal(src.V6)
	case 7:
		return json.Marshal(src.V7)
	case 8:
		return json.Marshal(src.V8)
	case 9:
		return json.Marshal(src.V9)
	case 10:
		return json.Marshal(src.V10)
	case 11:
		return json.Marshal(src.V11)
	case 12:
		return json.Marshal(src.V12)
	case 13:
		return json.Marshal(src.V13)
	case 14:
		return json.Marshal(src.V14)
	case 15:
		return json.Marshal(src.V15)
	default:
		return nil, fmt.Errorf("%w: invalid Variant15 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	{
		var v T10
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V10: v, Index: 10, Valid: true}
			return nil
		}
	}
	{
		var v T11
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V11: v, Index: 11, Valid: true}
			return nil
		}
	}
	{
		var v T12
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V12: v, Index: 12, Valid: true}
			return nil
		}
	}
	{
		var v T13
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V13: v, Index: 13, Valid: true}
			return nil
		}
	}
	{
		var v T14
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V14: v, Index: 14, Valid: true}
			return nil
		}
	}
	{
		var v T15
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{V15: v, Index: 15, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant15 alternative", ErrInvalidComposite)
}

func (src Variant15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}

// Variant16 represents a ClickHouse Variant with 16 alternative types.
// Index is the 1-based index of the active alternative; Index 0 with Valid false
// represents NULL.
type Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16 any] struct {
	V1    T1
	V2    T2
	V3    T3
	V4    T4
	V5    T5
	V6    T6
	V7    T7
	V8    T8
	V9    T9
	V10   T10
	V11   T11
	V12   T12
	V13   T13
	V14   T14
	V15   T15
	V16   T16
	Index int
	Valid bool
}

func (dst *Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]) Scan(src any) error {
	if src == nil {
		*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{}
		return nil
	}
	{
		var v T1
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	{
		var v T10
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V10: v, Index: 10, Valid: true}
			return nil
		}
	}
	{
		var v T11
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V11: v, Index: 11, Valid: true}
			return nil
		}
	}
	{
		var v T12
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V12: v, Index: 12, Valid: true}
			return nil
		}
	}
	{
		var v T13
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V13: v, Index: 13, Valid: true}
			return nil
		}
	}
	{
		var v T14
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V14: v, Index: 14, Valid: true}
			return nil
		}
	}
	{
		var v T15
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V15: v, Index: 15, Valid: true}
			return nil
		}
	}
	{
		var v T16
		if err := decodeInto(src, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V16: v, Index: 16, Valid: true}
			return nil
		}
	}
	return cannotScan(src, (*Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16])(nil))
}

func (src Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	switch src.Index {
	case 1:
		return encodeLiteral(src.V1)
	case 2:
		return encodeLiteral(src.V2)
	case 3:
		return encodeLiteral(src.V3)
	case 4:
		return encodeLiteral(src.V4)
	case 5:
		return encodeLiteral(src.V5)
	case 6:
		return encodeLiteral(src.V6)
	case 7:
		return encodeLiteral(src.V7)
	case 8:
		return encodeLiteral(src.V8)
	case 9:
		return encodeLiteral(src.V9)
	case 10:
		return encodeLiteral(src.V10)
	case 11:
		return encodeLiteral(src.V11)
	case 12:
		return encodeLiteral(src.V12)
	case 13:
		return encodeLiteral(src.V13)
	case 14:
		return encodeLiteral(src.V14)
	case 15:
		return encodeLiteral(src.V15)
	case 16:
		return encodeLiteral(src.V16)
	default:
		return "", fmt.Errorf("%w: invalid Variant16 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	switch src.Index {
	case 1:
		return encodeDriverValue(src.V1)
	case 2:
		return encodeDriverValue(src.V2)
	case 3:
		return encodeDriverValue(src.V3)
	case 4:
		return encodeDriverValue(src.V4)
	case 5:
		return encodeDriverValue(src.V5)
	case 6:
		return encodeDriverValue(src.V6)
	case 7:
		return encodeDriverValue(src.V7)
	case 8:
		return encodeDriverValue(src.V8)
	case 9:
		return encodeDriverValue(src.V9)
	case 10:
		return encodeDriverValue(src.V10)
	case 11:
		return encodeDriverValue(src.V11)
	case 12:
		return encodeDriverValue(src.V12)
	case 13:
		return encodeDriverValue(src.V13)
	case 14:
		return encodeDriverValue(src.V14)
	case 15:
		return encodeDriverValue(src.V15)
	case 16:
		return encodeDriverValue(src.V16)
	default:
		return nil, fmt.Errorf("%w: invalid Variant16 index %d", ErrInvalidValue, src.Index)
	}
}

func (src Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	switch src.Index {
	case 1:
		return json.Marshal(src.V1)
	case 2:
		return json.Marshal(src.V2)
	case 3:
		return json.Marshal(src.V3)
	case 4:
		return json.Marshal(src.V4)
	case 5:
		return json.Marshal(src.V5)
	case 6:
		return json.Marshal(src.V6)
	case 7:
		return json.Marshal(src.V7)
	case 8:
		return json.Marshal(src.V8)
	case 9:
		return json.Marshal(src.V9)
	case 10:
		return json.Marshal(src.V10)
	case 11:
		return json.Marshal(src.V11)
	case 12:
		return json.Marshal(src.V12)
	case 13:
		return json.Marshal(src.V13)
	case 14:
		return json.Marshal(src.V14)
	case 15:
		return json.Marshal(src.V15)
	case 16:
		return json.Marshal(src.V16)
	default:
		return nil, fmt.Errorf("%w: invalid Variant16 index %d", ErrInvalidValue, src.Index)
	}
}

func (dst *Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{}
		return nil
	}
	{
		var v T1
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V1: v, Index: 1, Valid: true}
			return nil
		}
	}
	{
		var v T2
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V2: v, Index: 2, Valid: true}
			return nil
		}
	}
	{
		var v T3
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V3: v, Index: 3, Valid: true}
			return nil
		}
	}
	{
		var v T4
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V4: v, Index: 4, Valid: true}
			return nil
		}
	}
	{
		var v T5
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V5: v, Index: 5, Valid: true}
			return nil
		}
	}
	{
		var v T6
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V6: v, Index: 6, Valid: true}
			return nil
		}
	}
	{
		var v T7
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V7: v, Index: 7, Valid: true}
			return nil
		}
	}
	{
		var v T8
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V8: v, Index: 8, Valid: true}
			return nil
		}
	}
	{
		var v T9
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V9: v, Index: 9, Valid: true}
			return nil
		}
	}
	{
		var v T10
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V10: v, Index: 10, Valid: true}
			return nil
		}
	}
	{
		var v T11
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V11: v, Index: 11, Valid: true}
			return nil
		}
	}
	{
		var v T12
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V12: v, Index: 12, Valid: true}
			return nil
		}
	}
	{
		var v T13
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V13: v, Index: 13, Valid: true}
			return nil
		}
	}
	{
		var v T14
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V14: v, Index: 14, Valid: true}
			return nil
		}
	}
	{
		var v T15
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V15: v, Index: 15, Valid: true}
			return nil
		}
	}
	{
		var v T16
		if err := decodeJSONInto(data, &v); err == nil {
			*dst = Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{V16: v, Index: 16, Valid: true}
			return nil
		}
	}
	return fmt.Errorf("%w: value does not match any Variant16 alternative", ErrInvalidComposite)
}

func (src Variant16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}
