package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"math"
	"net/netip"
)

// IPv4 represents a ClickHouse IPv4 value. ClickHouse stores IPv4 internally as
// a UInt32, and drivers may return it as text, 4 packed bytes or an unsigned
// integer. Value writes the canonical textual form.
type IPv4 struct {
	Addr  netip.Addr
	Valid bool
}

// ParseIPv4 parses an IPv4 address literal.
func ParseIPv4(s string) (IPv4, error) {
	addr, err := netip.ParseAddr(s)
	if err != nil || !addr.Is4() {
		return IPv4{}, fmt.Errorf("%w: %q", ErrInvalidIP, s)
	}
	return IPv4{Addr: addr, Valid: true}, nil
}

// MustParseIPv4 is like ParseIPv4 but panics on error.
func MustParseIPv4(s string) IPv4 {
	v, err := ParseIPv4(s)
	if err != nil {
		panic(err)
	}
	return v
}

func (dst *IPv4) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*dst = IPv4{}
		return nil
	case netip.Addr:
		if !v.IsValid() || !v.Is4() {
			return fmt.Errorf("%w: %s is not an IPv4 address", ErrInvalidIP, v)
		}
		*dst = IPv4{Addr: v, Valid: true}
		return nil
	case [4]byte:
		*dst = IPv4{Addr: netip.AddrFrom4(v), Valid: true}
		return nil
	case string:
		return dst.scanText(v)
	case []byte:
		if len(v) == 4 {
			var raw [4]byte
			copy(raw[:], v)
			*dst = IPv4{Addr: netip.AddrFrom4(raw), Valid: true}
			return nil
		}
		return dst.scanText(string(v))
	case int:
		return dst.scanUint(uint64(v))
	case int8:
		return dst.scanUint(uint64(v))
	case int16:
		return dst.scanUint(uint64(v))
	case int32:
		return dst.scanUint(uint64(v))
	case int64:
		return dst.scanUint(uint64(v))
	case uint:
		return dst.scanUint(uint64(v))
	case uint8:
		return dst.scanUint(uint64(v))
	case uint16:
		return dst.scanUint(uint64(v))
	case uint32:
		return dst.scanUint(uint64(v))
	case uint64:
		return dst.scanUint(v)
	default:
		return cannotScan(src, (*IPv4)(nil))
	}
}

func (dst *IPv4) scanUint(v uint64) error {
	if v > math.MaxUint32 {
		return fmt.Errorf("%w: %d does not fit in %s", ErrOutOfRange, v, TypeIPv4)
	}
	*dst = IPv4{Addr: netip.AddrFrom4([4]byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}), Valid: true}
	return nil
}

func (dst *IPv4) scanText(s string) error {
	addr, err := netip.ParseAddr(s)
	if err != nil || !addr.Is4() {
		return fmt.Errorf("%w: %q", ErrInvalidIP, s)
	}
	*dst = IPv4{Addr: addr, Valid: true}
	return nil
}

func (src IPv4) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.Addr.String(), nil
}

func (src IPv4) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.Addr.String())
}

func (dst *IPv4) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = IPv4{}
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	return dst.scanText(s)
}

func (src IPv4) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return quoteLiteral(src.Addr.String()), nil
}

func (src IPv4) keyString() string {
	if !src.Valid {
		return "null"
	}
	return src.Addr.String()
}

// IPv6 represents a ClickHouse IPv6 value stored as 16 bytes.
type IPv6 struct {
	Addr  netip.Addr
	Valid bool
}

// ParseIPv6 parses an IPv6 address literal.
func ParseIPv6(s string) (IPv6, error) {
	addr, err := netip.ParseAddr(s)
	if err != nil || !addr.Is6() {
		return IPv6{}, fmt.Errorf("%w: %q", ErrInvalidIP, s)
	}
	return IPv6{Addr: addr, Valid: true}, nil
}

// MustParseIPv6 is like ParseIPv6 but panics on error.
func MustParseIPv6(s string) IPv6 {
	v, err := ParseIPv6(s)
	if err != nil {
		panic(err)
	}
	return v
}

func (dst *IPv6) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*dst = IPv6{}
		return nil
	case netip.Addr:
		if !v.IsValid() || !v.Is6() {
			return fmt.Errorf("%w: %s is not an IPv6 address", ErrInvalidIP, v)
		}
		*dst = IPv6{Addr: v, Valid: true}
		return nil
	case [16]byte:
		*dst = IPv6{Addr: netip.AddrFrom16(v), Valid: true}
		return nil
	case string:
		return dst.scanText(v)
	case []byte:
		if len(v) == 16 {
			if isPrintableASCII(v) {
				if addr, err := netip.ParseAddr(string(v)); err == nil && addr.Is6() {
					*dst = IPv6{Addr: addr, Valid: true}
					return nil
				}
			}
			var raw [16]byte
			copy(raw[:], v)
			*dst = IPv6{Addr: netip.AddrFrom16(raw), Valid: true}
			return nil
		}
		return dst.scanText(string(v))
	default:
		return cannotScan(src, (*IPv6)(nil))
	}
}

func isPrintableASCII(b []byte) bool {
	for _, c := range b {
		if c < 0x20 || c > 0x7e {
			return false
		}
	}
	return true
}

func (dst *IPv6) scanText(s string) error {
	addr, err := netip.ParseAddr(s)
	if err != nil || !addr.Is6() {
		return fmt.Errorf("%w: %q", ErrInvalidIP, s)
	}
	*dst = IPv6{Addr: addr, Valid: true}
	return nil
}

func (src IPv6) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.Addr.String(), nil
}

func (src IPv6) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.Addr.String())
}

func (dst *IPv6) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = IPv6{}
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	return dst.scanText(s)
}

func (src IPv6) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return quoteLiteral(src.Addr.String()), nil
}

func (src IPv6) keyString() string {
	if !src.Valid {
		return "null"
	}
	return src.Addr.String()
}
