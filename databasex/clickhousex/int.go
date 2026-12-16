package clickhousex

import (
	"database/sql/driver"
	"strconv"
)

// Int8 represents a ClickHouse Int8 value.
type Int8 struct {
	Int8  int8
	Valid bool
}

func (dst *Int8) Scan(src any) error {
	valid, err := scanSigned[int8](src, &dst.Int8)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src Int8) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return int64(src.Int8), nil
}

func (src Int8) MarshalJSON() ([]byte, error) { return marshalSignedJSON(src.Int8, src.Valid) }

func (dst *Int8) UnmarshalJSON(data []byte) error {
	v, valid, err := unmarshalSignedJSON[int8](data)
	if err != nil {
		return err
	}
	*dst = Int8{Int8: v, Valid: valid}
	return nil
}

func (src Int8) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return strconv.FormatInt(int64(src.Int8), 10), nil
}

func (src Int8) keyString() string {
	if !src.Valid {
		return "null"
	}
	return strconv.FormatInt(int64(src.Int8), 10)
}

// Int16 represents a ClickHouse Int16 value.
type Int16 struct {
	Int16 int16
	Valid bool
}

func (dst *Int16) Scan(src any) error {
	valid, err := scanSigned[int16](src, &dst.Int16)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src Int16) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return int64(src.Int16), nil
}

func (src Int16) MarshalJSON() ([]byte, error) { return marshalSignedJSON(src.Int16, src.Valid) }

func (dst *Int16) UnmarshalJSON(data []byte) error {
	v, valid, err := unmarshalSignedJSON[int16](data)
	if err != nil {
		return err
	}
	*dst = Int16{Int16: v, Valid: valid}
	return nil
}

func (src Int16) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return strconv.FormatInt(int64(src.Int16), 10), nil
}

func (src Int16) keyString() string {
	if !src.Valid {
		return "null"
	}
	return strconv.FormatInt(int64(src.Int16), 10)
}

// Int32 represents a ClickHouse Int32 value.
type Int32 struct {
	Int32 int32
	Valid bool
}

func (dst *Int32) Scan(src any) error {
	valid, err := scanSigned[int32](src, &dst.Int32)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src Int32) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return int64(src.Int32), nil
}

func (src Int32) MarshalJSON() ([]byte, error) { return marshalSignedJSON(src.Int32, src.Valid) }

func (dst *Int32) UnmarshalJSON(data []byte) error {
	v, valid, err := unmarshalSignedJSON[int32](data)
	if err != nil {
		return err
	}
	*dst = Int32{Int32: v, Valid: valid}
	return nil
}

func (src Int32) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return strconv.FormatInt(int64(src.Int32), 10), nil
}

func (src Int32) keyString() string {
	if !src.Valid {
		return "null"
	}
	return strconv.FormatInt(int64(src.Int32), 10)
}

// Int64 represents a ClickHouse Int64 value.
type Int64 struct {
	Int64 int64
	Valid bool
}

func (dst *Int64) Scan(src any) error {
	valid, err := scanSigned[int64](src, &dst.Int64)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src Int64) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.Int64, nil
}

func (src Int64) MarshalJSON() ([]byte, error) { return marshalSignedJSON(src.Int64, src.Valid) }

func (dst *Int64) UnmarshalJSON(data []byte) error {
	v, valid, err := unmarshalSignedJSON[int64](data)
	if err != nil {
		return err
	}
	*dst = Int64{Int64: v, Valid: valid}
	return nil
}

func (src Int64) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return strconv.FormatInt(src.Int64, 10), nil
}

func (src Int64) keyString() string {
	if !src.Valid {
		return "null"
	}
	return strconv.FormatInt(src.Int64, 10)
}

// UInt8 represents a ClickHouse UInt8 value.
type UInt8 struct {
	Uint8 uint8
	Valid bool
}

func (dst *UInt8) Scan(src any) error {
	valid, err := scanUnsigned[uint8](src, &dst.Uint8)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src UInt8) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return uint64(src.Uint8), nil
}

func (src UInt8) MarshalJSON() ([]byte, error) {
	return marshalUnsignedJSON(src.Uint8, src.Valid)
}

func (dst *UInt8) UnmarshalJSON(data []byte) error {
	v, valid, err := unmarshalUnsignedJSON[uint8](data)
	if err != nil {
		return err
	}
	*dst = UInt8{Uint8: v, Valid: valid}
	return nil
}

func (src UInt8) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return strconv.FormatUint(uint64(src.Uint8), 10), nil
}

func (src UInt8) keyString() string {
	if !src.Valid {
		return "null"
	}
	return strconv.FormatUint(uint64(src.Uint8), 10)
}

// UInt16 represents a ClickHouse UInt16 value.
type UInt16 struct {
	Uint16 uint16
	Valid  bool
}

func (dst *UInt16) Scan(src any) error {
	valid, err := scanUnsigned[uint16](src, &dst.Uint16)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src UInt16) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return uint64(src.Uint16), nil
}

func (src UInt16) MarshalJSON() ([]byte, error) {
	return marshalUnsignedJSON(src.Uint16, src.Valid)
}

func (dst *UInt16) UnmarshalJSON(data []byte) error {
	v, valid, err := unmarshalUnsignedJSON[uint16](data)
	if err != nil {
		return err
	}
	*dst = UInt16{Uint16: v, Valid: valid}
	return nil
}

func (src UInt16) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return strconv.FormatUint(uint64(src.Uint16), 10), nil
}

func (src UInt16) keyString() string {
	if !src.Valid {
		return "null"
	}
	return strconv.FormatUint(uint64(src.Uint16), 10)
}

// UInt32 represents a ClickHouse UInt32 value.
type UInt32 struct {
	Uint32 uint32
	Valid  bool
}

func (dst *UInt32) Scan(src any) error {
	valid, err := scanUnsigned[uint32](src, &dst.Uint32)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src UInt32) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return uint64(src.Uint32), nil
}

func (src UInt32) MarshalJSON() ([]byte, error) {
	return marshalUnsignedJSON(src.Uint32, src.Valid)
}

func (dst *UInt32) UnmarshalJSON(data []byte) error {
	v, valid, err := unmarshalUnsignedJSON[uint32](data)
	if err != nil {
		return err
	}
	*dst = UInt32{Uint32: v, Valid: valid}
	return nil
}

func (src UInt32) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return strconv.FormatUint(uint64(src.Uint32), 10), nil
}

func (src UInt32) keyString() string {
	if !src.Valid {
		return "null"
	}
	return strconv.FormatUint(uint64(src.Uint32), 10)
}

// UInt64 represents a ClickHouse UInt64 value.
type UInt64 struct {
	Uint64 uint64
	Valid  bool
}

func (dst *UInt64) Scan(src any) error {
	valid, err := scanUnsigned[uint64](src, &dst.Uint64)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src UInt64) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.Uint64, nil
}

func (src UInt64) MarshalJSON() ([]byte, error) {
	return marshalUnsignedJSON(src.Uint64, src.Valid)
}

func (dst *UInt64) UnmarshalJSON(data []byte) error {
	v, valid, err := unmarshalUnsignedJSON[uint64](data)
	if err != nil {
		return err
	}
	*dst = UInt64{Uint64: v, Valid: valid}
	return nil
}

func (src UInt64) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return strconv.FormatUint(src.Uint64, 10), nil
}

func (src UInt64) keyString() string {
	if !src.Valid {
		return "null"
	}
	return strconv.FormatUint(src.Uint64, 10)
}
