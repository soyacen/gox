package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
)

// coerceBigInt converts a driver value into a big.Int.
func coerceBigInt(src any) (*big.Int, bool, error) {
	switch v := src.(type) {
	case nil:
		return nil, true, nil
	case *big.Int:
		if v == nil {
			return new(big.Int), false, nil
		}
		return new(big.Int).Set(v), false, nil
	case big.Int:
		return new(big.Int).Set(&v), false, nil
	case int:
		return big.NewInt(int64(v)), false, nil
	case int8:
		return big.NewInt(int64(v)), false, nil
	case int16:
		return big.NewInt(int64(v)), false, nil
	case int32:
		return big.NewInt(int64(v)), false, nil
	case int64:
		return big.NewInt(v), false, nil
	case uint:
		return new(big.Int).SetUint64(uint64(v)), false, nil
	case uint8:
		return new(big.Int).SetUint64(uint64(v)), false, nil
	case uint16:
		return new(big.Int).SetUint64(uint64(v)), false, nil
	case uint32:
		return new(big.Int).SetUint64(uint64(v)), false, nil
	case uint64:
		return new(big.Int).SetUint64(v), false, nil
	case json.Number:
		return parseBigIntLiteral(string(v), "json.Number")
	case string:
		return parseBigIntLiteral(v, "string")
	case []byte:
		return parseBigIntLiteral(string(v), "[]byte")
	default:
		return nil, false, cannotScan(src, (*big.Int)(nil))
	}
}

func parseBigIntLiteral(s string, kind string) (*big.Int, bool, error) {
	raw := s
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, false, fmt.Errorf("%w: cannot parse %s %q as integer", ErrCannotScan, kind, raw)
	}
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return nil, false, fmt.Errorf("%w: cannot parse %s %q as integer", ErrCannotScan, kind, raw)
	}
	return n, false, nil
}

func bigSignedBounds(bits int) (*big.Int, *big.Int) {
	hi := new(big.Int).Lsh(big.NewInt(1), uint(bits-1))
	hi.Sub(hi, big.NewInt(1))
	lo := new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), uint(bits-1)))
	return lo, hi
}

func bigUnsignedBound(bits int) *big.Int {
	return new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(bits)), big.NewInt(1))
}

func checkSignedRange(n *big.Int, bits int, typeName string) error {
	lo, hi := bigSignedBounds(bits)
	if n.Cmp(lo) < 0 || n.Cmp(hi) > 0 {
		return fmt.Errorf("%w: %s does not fit in %s", ErrOutOfRange, n.String(), typeName)
	}
	return nil
}

func checkUnsignedRange(n *big.Int, bits int, typeName string) error {
	if n.Sign() < 0 {
		return fmt.Errorf("%w: %s does not fit in %s", ErrOutOfRange, n.String(), typeName)
	}
	hi := bigUnsignedBound(bits)
	if n.Cmp(hi) > 0 {
		return fmt.Errorf("%w: %s does not fit in %s", ErrOutOfRange, n.String(), typeName)
	}
	return nil
}

func scanBigSigned(src any, dst **big.Int, bits int, typeName string) (bool, error) {
	n, isNull, err := coerceBigInt(src)
	if err != nil {
		return false, err
	}
	if isNull {
		*dst = nil
		return false, nil
	}
	if err := checkSignedRange(n, bits, typeName); err != nil {
		return false, err
	}
	*dst = n
	return true, nil
}

func scanBigUnsigned(src any, dst **big.Int, bits int, typeName string) (bool, error) {
	n, isNull, err := coerceBigInt(src)
	if err != nil {
		return false, err
	}
	if isNull {
		*dst = nil
		return false, nil
	}
	if err := checkUnsignedRange(n, bits, typeName); err != nil {
		return false, err
	}
	*dst = n
	return true, nil
}

func bigOrZero(n *big.Int) *big.Int {
	if n == nil {
		return new(big.Int)
	}
	return n
}

func bigValue(n *big.Int, valid bool) (driver.Value, error) {
	if !valid {
		return nil, nil
	}
	return bigOrZero(n).String(), nil
}

func marshalBigJSON(n *big.Int, valid bool) ([]byte, error) {
	if !valid {
		return []byte("null"), nil
	}
	return []byte(bigOrZero(n).String()), nil
}

func unmarshalBigJSON(data []byte, bits int, unsigned bool, typeName string) (*big.Int, bool, error) {
	if isJSONNull(data) {
		return nil, false, nil
	}
	raw := strings.TrimSpace(string(data))
	if len(raw) > 1 && raw[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, false, err
		}
		raw = s
	}
	n, _, err := parseBigIntLiteral(raw, "JSON")
	if err != nil {
		return nil, false, err
	}
	if unsigned {
		if err := checkUnsignedRange(n, bits, typeName); err != nil {
			return nil, false, err
		}
	} else {
		if err := checkSignedRange(n, bits, typeName); err != nil {
			return nil, false, err
		}
	}
	return n, true, nil
}

func bigLiteral(n *big.Int, valid bool) (string, error) {
	if !valid {
		return "NULL", nil
	}
	return bigOrZero(n).String(), nil
}

func bigKeyString(n *big.Int, valid bool) string {
	if !valid {
		return "null"
	}
	return bigOrZero(n).String()
}

// Int128 represents a ClickHouse Int128 value.
type Int128 struct {
	Int   *big.Int
	Valid bool
}

func (dst *Int128) Scan(src any) error {
	valid, err := scanBigSigned(src, &dst.Int, 128, TypeInt128)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src Int128) Value() (driver.Value, error) { return bigValue(src.Int, src.Valid) }
func (src Int128) MarshalJSON() ([]byte, error) { return marshalBigJSON(src.Int, src.Valid) }
func (dst *Int128) UnmarshalJSON(data []byte) error {
	n, valid, err := unmarshalBigJSON(data, 128, false, TypeInt128)
	if err != nil {
		return err
	}
	*dst = Int128{Int: n, Valid: valid}
	return nil
}
func (src Int128) clickHouseLiteral() (string, error) { return bigLiteral(src.Int, src.Valid) }
func (src Int128) keyString() string                  { return bigKeyString(src.Int, src.Valid) }

// Int256 represents a ClickHouse Int256 value.
type Int256 struct {
	Int   *big.Int
	Valid bool
}

func (dst *Int256) Scan(src any) error {
	valid, err := scanBigSigned(src, &dst.Int, 256, TypeInt256)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src Int256) Value() (driver.Value, error) { return bigValue(src.Int, src.Valid) }
func (src Int256) MarshalJSON() ([]byte, error) { return marshalBigJSON(src.Int, src.Valid) }
func (dst *Int256) UnmarshalJSON(data []byte) error {
	n, valid, err := unmarshalBigJSON(data, 256, false, TypeInt256)
	if err != nil {
		return err
	}
	*dst = Int256{Int: n, Valid: valid}
	return nil
}
func (src Int256) clickHouseLiteral() (string, error) { return bigLiteral(src.Int, src.Valid) }
func (src Int256) keyString() string                  { return bigKeyString(src.Int, src.Valid) }

// Int512 represents a ClickHouse Int512 value.
type Int512 struct {
	Int   *big.Int
	Valid bool
}

func (dst *Int512) Scan(src any) error {
	valid, err := scanBigSigned(src, &dst.Int, 512, TypeInt512)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src Int512) Value() (driver.Value, error) { return bigValue(src.Int, src.Valid) }
func (src Int512) MarshalJSON() ([]byte, error) { return marshalBigJSON(src.Int, src.Valid) }
func (dst *Int512) UnmarshalJSON(data []byte) error {
	n, valid, err := unmarshalBigJSON(data, 512, false, TypeInt512)
	if err != nil {
		return err
	}
	*dst = Int512{Int: n, Valid: valid}
	return nil
}
func (src Int512) clickHouseLiteral() (string, error) { return bigLiteral(src.Int, src.Valid) }
func (src Int512) keyString() string                  { return bigKeyString(src.Int, src.Valid) }

// UInt128 represents a ClickHouse UInt128 value.
type UInt128 struct {
	Uint  *big.Int
	Valid bool
}

func (dst *UInt128) Scan(src any) error {
	valid, err := scanBigUnsigned(src, &dst.Uint, 128, TypeUInt128)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src UInt128) Value() (driver.Value, error) { return bigValue(src.Uint, src.Valid) }
func (src UInt128) MarshalJSON() ([]byte, error) { return marshalBigJSON(src.Uint, src.Valid) }
func (dst *UInt128) UnmarshalJSON(data []byte) error {
	n, valid, err := unmarshalBigJSON(data, 128, true, TypeUInt128)
	if err != nil {
		return err
	}
	*dst = UInt128{Uint: n, Valid: valid}
	return nil
}
func (src UInt128) clickHouseLiteral() (string, error) { return bigLiteral(src.Uint, src.Valid) }
func (src UInt128) keyString() string                  { return bigKeyString(src.Uint, src.Valid) }

// UInt256 represents a ClickHouse UInt256 value.
type UInt256 struct {
	Uint  *big.Int
	Valid bool
}

func (dst *UInt256) Scan(src any) error {
	valid, err := scanBigUnsigned(src, &dst.Uint, 256, TypeUInt256)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src UInt256) Value() (driver.Value, error) { return bigValue(src.Uint, src.Valid) }
func (src UInt256) MarshalJSON() ([]byte, error) { return marshalBigJSON(src.Uint, src.Valid) }
func (dst *UInt256) UnmarshalJSON(data []byte) error {
	n, valid, err := unmarshalBigJSON(data, 256, true, TypeUInt256)
	if err != nil {
		return err
	}
	*dst = UInt256{Uint: n, Valid: valid}
	return nil
}
func (src UInt256) clickHouseLiteral() (string, error) { return bigLiteral(src.Uint, src.Valid) }
func (src UInt256) keyString() string                  { return bigKeyString(src.Uint, src.Valid) }

// UInt512 represents a ClickHouse UInt512 value.
type UInt512 struct {
	Uint  *big.Int
	Valid bool
}

func (dst *UInt512) Scan(src any) error {
	valid, err := scanBigUnsigned(src, &dst.Uint, 512, TypeUInt512)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src UInt512) Value() (driver.Value, error) { return bigValue(src.Uint, src.Valid) }
func (src UInt512) MarshalJSON() ([]byte, error) { return marshalBigJSON(src.Uint, src.Valid) }
func (dst *UInt512) UnmarshalJSON(data []byte) error {
	n, valid, err := unmarshalBigJSON(data, 512, true, TypeUInt512)
	if err != nil {
		return err
	}
	*dst = UInt512{Uint: n, Valid: valid}
	return nil
}
func (src UInt512) clickHouseLiteral() (string, error) { return bigLiteral(src.Uint, src.Valid) }
func (src UInt512) keyString() string                  { return bigKeyString(src.Uint, src.Valid) }
