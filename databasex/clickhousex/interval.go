package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// IntervalUnit identifies a ClickHouse interval unit.
type IntervalUnit int

const (
	IntervalUnitNone IntervalUnit = iota
	IntervalUnitNanosecond
	IntervalUnitMicrosecond
	IntervalUnitMillisecond
	IntervalUnitSecond
	IntervalUnitMinute
	IntervalUnitHour
	IntervalUnitDay
	IntervalUnitWeek
	IntervalUnitMonth
	IntervalUnitQuarter
	IntervalUnitYear
)

// String returns the ClickHouse unit name in upper case.
func (u IntervalUnit) String() string {
	switch u {
	case IntervalUnitNanosecond:
		return "NANOSECOND"
	case IntervalUnitMicrosecond:
		return "MICROSECOND"
	case IntervalUnitMillisecond:
		return "MILLISECOND"
	case IntervalUnitSecond:
		return "SECOND"
	case IntervalUnitMinute:
		return "MINUTE"
	case IntervalUnitHour:
		return "HOUR"
	case IntervalUnitDay:
		return "DAY"
	case IntervalUnitWeek:
		return "WEEK"
	case IntervalUnitMonth:
		return "MONTH"
	case IntervalUnitQuarter:
		return "QUARTER"
	case IntervalUnitYear:
		return "YEAR"
	default:
		return ""
	}
}

// ParseIntervalUnit parses an interval unit name case-insensitively.
func ParseIntervalUnit(s string) (IntervalUnit, error) {
	u := strings.ToUpper(strings.TrimSpace(s))
	u = strings.TrimSuffix(u, "S")
	switch u {
	case "NANOSECOND":
		return IntervalUnitNanosecond, nil
	case "MICROSECOND":
		return IntervalUnitMicrosecond, nil
	case "MILLISECOND":
		return IntervalUnitMillisecond, nil
	case "SECOND":
		return IntervalUnitSecond, nil
	case "MINUTE":
		return IntervalUnitMinute, nil
	case "HOUR":
		return IntervalUnitHour, nil
	case "DAY":
		return IntervalUnitDay, nil
	case "WEEK":
		return IntervalUnitWeek, nil
	case "MONTH":
		return IntervalUnitMonth, nil
	case "QUARTER":
		return IntervalUnitQuarter, nil
	case "YEAR":
		return IntervalUnitYear, nil
	default:
		return IntervalUnitNone, fmt.Errorf("%w: unknown interval unit %q", ErrInvalidInterval, s)
	}
}

// TypeName returns the ClickHouse type name for the interval, for example
// "IntervalDay".
func (u IntervalUnit) TypeName() string {
	if u == IntervalUnitNone {
		return TypeInterval
	}
	name := u.String()
	return "Interval" + name[:1] + strings.ToLower(name[1:])
}

// ClickHouse interval data type aliases. Each interval type shares the same Go
// representation and records its unit in the Unit field.
type IntervalNanosecond = Interval
type IntervalMicrosecond = Interval
type IntervalMillisecond = Interval
type IntervalSecond = Interval
type IntervalMinute = Interval
type IntervalHour = Interval
type IntervalDay = Interval
type IntervalWeek = Interval
type IntervalMonth = Interval
type IntervalQuarter = Interval
type IntervalYear = Interval

// Interval represents a ClickHouse Interval value.
type Interval struct {
	Count int64
	Unit  IntervalUnit
	Valid bool
}

func (dst *Interval) Scan(src any) error {
	if src == nil {
		*dst = Interval{}
		return nil
	}
	unit := dst.Unit
	switch v := src.(type) {
	case string:
		return dst.scanString(v, unit)
	case []byte:
		return dst.scanString(string(v), unit)
	case int:
		*dst = Interval{Count: int64(v), Unit: unit, Valid: true}
		return nil
	case int8:
		*dst = Interval{Count: int64(v), Unit: unit, Valid: true}
		return nil
	case int16:
		*dst = Interval{Count: int64(v), Unit: unit, Valid: true}
		return nil
	case int32:
		*dst = Interval{Count: int64(v), Unit: unit, Valid: true}
		return nil
	case int64:
		*dst = Interval{Count: v, Unit: unit, Valid: true}
		return nil
	case uint:
		return dst.scanUint(uint64(v), unit)
	case uint8:
		return dst.scanUint(uint64(v), unit)
	case uint16:
		return dst.scanUint(uint64(v), unit)
	case uint32:
		return dst.scanUint(uint64(v), unit)
	case uint64:
		return dst.scanUint(v, unit)
	default:
		return cannotScan(src, (*Interval)(nil))
	}
}

func (dst *Interval) scanUint(v uint64, unit IntervalUnit) error {
	if v > 1<<63-1 {
		return fmt.Errorf("%w: %d does not fit in %s", ErrOutOfRange, v, TypeInterval)
	}
	*dst = Interval{Count: int64(v), Unit: unit, Valid: true}
	return nil
}

func (dst *Interval) scanString(s string, unit IntervalUnit) error {
	raw := s
	s = strings.TrimSpace(s)
	if s == "" {
		return fmt.Errorf("%w: empty literal", ErrInvalidInterval)
	}
	fields := strings.Fields(s)
	if len(fields) == 1 {
		if n, err := strconv.ParseInt(fields[0], 10, 64); err == nil {
			*dst = Interval{Count: n, Unit: unit, Valid: true}
			return nil
		}
		if u, err := ParseIntervalUnit(fields[0]); err == nil {
			*dst = Interval{Count: 1, Unit: u, Valid: true}
			return nil
		}
		return fmt.Errorf("%w: %q", ErrInvalidInterval, raw)
	}
	if len(fields) == 2 {
		if strings.EqualFold(fields[0], "INTERVAL") {
			return dst.scanString(fields[1], unit)
		}
		n, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil {
			return fmt.Errorf("%w: %q", ErrInvalidInterval, raw)
		}
		u, err := ParseIntervalUnit(fields[1])
		if err != nil {
			return err
		}
		*dst = Interval{Count: n, Unit: u, Valid: true}
		return nil
	}
	if len(fields) == 3 && strings.EqualFold(fields[0], "INTERVAL") {
		n, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			return fmt.Errorf("%w: %q", ErrInvalidInterval, raw)
		}
		u, err := ParseIntervalUnit(fields[2])
		if err != nil {
			return err
		}
		*dst = Interval{Count: n, Unit: u, Valid: true}
		return nil
	}
	return fmt.Errorf("%w: %q", ErrInvalidInterval, raw)
}

func (src Interval) format() string {
	if src.Unit == IntervalUnitNone {
		return strconv.FormatInt(src.Count, 10)
	}
	return strconv.FormatInt(src.Count, 10) + " " + src.Unit.String()
}

func (src Interval) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return strconv.FormatInt(src.Count, 10), nil
}

func (src Interval) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.format())
}

func (dst *Interval) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Interval{}
		return nil
	}
	raw := strings.TrimSpace(string(data))
	if len(raw) > 1 && raw[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		return dst.scanString(s, dst.Unit)
	}
	var n int64
	if err := json.Unmarshal(data, &n); err != nil {
		return err
	}
	*dst = Interval{Count: n, Unit: dst.Unit, Valid: true}
	return nil
}

func (src Interval) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return strconv.FormatInt(src.Count, 10), nil
}

func (src Interval) keyString() string {
	if !src.Valid {
		return "null"
	}
	return src.format()
}
