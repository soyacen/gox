package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

// Float32 represents a ClickHouse Float32 value.
type Float32 struct {
	// Float32 is the single precision value.
	Float32 float32
	// Valid reports whether the value is not NULL.
	Valid bool
}

// Scan implements the database/sql.Scanner interface.
func (dst *Float32) Scan(src any) error {
	v, isNull, err := coerceFloat64(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Float32{}
		return nil
	}
	if !math.IsNaN(v) && !math.IsInf(v, 0) && (v > math.MaxFloat32 || v < -math.MaxFloat32) {
		return fmt.Errorf("%w: %v does not fit in %s", ErrOutOfRange, v, TypeFloat32)
	}
	*dst = Float32{Float32: float32(v), Valid: true}
	return nil
}

// Value implements the database/sql/driver.Valuer interface.
func (src Float32) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return float64(src.Float32), nil
}

// MarshalJSON implements the encoding/json.Marshaler interface.
func (src Float32) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.Float32)
}

// UnmarshalJSON implements the encoding/json.Unmarshaler interface.
func (dst *Float32) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Float32{}
		return nil
	}
	var v float32
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*dst = Float32{Float32: v, Valid: true}
	return nil
}

func (src Float32) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return strconv.FormatFloat(float64(src.Float32), 'g', -1, 32), nil
}

func (src Float32) keyString() string {
	if !src.Valid {
		return "null"
	}
	return strconv.FormatFloat(float64(src.Float32), 'g', -1, 32)
}

// Float64 represents a ClickHouse Float64 value.
type Float64 struct {
	// Float64 is the double precision value.
	Float64 float64
	// Valid reports whether the value is not NULL.
	Valid bool
}

// Scan implements the database/sql.Scanner interface.
func (dst *Float64) Scan(src any) error {
	v, isNull, err := coerceFloat64(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Float64{}
		return nil
	}
	*dst = Float64{Float64: v, Valid: true}
	return nil
}

// Value implements the database/sql/driver.Valuer interface.
func (src Float64) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.Float64, nil
}

// MarshalJSON implements the encoding/json.Marshaler interface.
func (src Float64) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.Float64)
}

// UnmarshalJSON implements the encoding/json.Unmarshaler interface.
func (dst *Float64) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Float64{}
		return nil
	}
	var v float64
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*dst = Float64{Float64: v, Valid: true}
	return nil
}

func (src Float64) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return strconv.FormatFloat(src.Float64, 'g', -1, 64), nil
}

func (src Float64) keyString() string {
	if !src.Valid {
		return "null"
	}
	return strconv.FormatFloat(src.Float64, 'g', -1, 64)
}

// BFloat16 represents a ClickHouse BFloat16 value, a 16-bit floating point
// number with an 8-bit exponent and a 7-bit mantissa. Values are stored in a
// float32 rounded to bfloat16 precision.
type BFloat16 struct {
	// Float32 is the bfloat16 value widened to float32.
	Float32 float32
	// Valid reports whether the value is not NULL.
	Valid bool
}

// roundToBFloat16 rounds a float32 to the nearest even bfloat16 value and
// widens it back to float32.
func roundToBFloat16(f float32) float32 {
	bits := math.Float32bits(f)
	if math.IsNaN(float64(f)) {
		return f
	}
	// Round to nearest even on the lower 16 bits.
	lsb := (bits >> 16) & 1
	bits += 0x7fff + lsb
	bits &= 0xffff0000
	return math.Float32frombits(bits)
}

// Scan implements the database/sql.Scanner interface.
func (dst *BFloat16) Scan(src any) error {
	v, isNull, err := coerceFloat64(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = BFloat16{}
		return nil
	}
	if !math.IsNaN(v) && !math.IsInf(v, 0) && (v > math.MaxFloat32 || v < -math.MaxFloat32) {
		return fmt.Errorf("%w: %v does not fit in %s", ErrOutOfRange, v, TypeBFloat16)
	}
	*dst = BFloat16{Float32: roundToBFloat16(float32(v)), Valid: true}
	return nil
}

// Value implements the database/sql/driver.Valuer interface.
func (src BFloat16) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return float64(src.Float32), nil
}

// MarshalJSON implements the encoding/json.Marshaler interface.
func (src BFloat16) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.Float32)
}

// UnmarshalJSON implements the encoding/json.Unmarshaler interface.
func (dst *BFloat16) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = BFloat16{}
		return nil
	}
	var v float32
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*dst = BFloat16{Float32: roundToBFloat16(v), Valid: true}
	return nil
}

func (src BFloat16) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return strconv.FormatFloat(float64(src.Float32), 'g', -1, 32), nil
}

func (src BFloat16) keyString() string {
	if !src.Valid {
		return "null"
	}
	return strconv.FormatFloat(float64(src.Float32), 'g', -1, 32)
}
