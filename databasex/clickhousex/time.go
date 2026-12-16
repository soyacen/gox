package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// maxClickHouseTime is the largest magnitude representable by ClickHouse Time
// and Time64: 999:59:59.999999999.
const maxClickHouseTime = 999*time.Hour + 59*time.Minute + 59*time.Second + 999999999*time.Nanosecond

// Time represents a ClickHouse Time or Time64 value. Unlike MySQL TIME it is
// signed and has the range [-999:59:59, 999:59:59] with optional sub-second
// precision up to nanoseconds.
type Time struct {
	Duration time.Duration
	Valid    bool
}

// Time64 represents a ClickHouse Time64(precision) value.
type Time64 = Time

func (dst *Time) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*dst = Time{}
		return nil
	case time.Duration:
		if v > maxClickHouseTime || v < -maxClickHouseTime {
			return fmt.Errorf("%w: %s does not fit in %s", ErrOutOfRange, v, TypeTime)
		}
		*dst = Time{Duration: v, Valid: true}
		return nil
	case string:
		return dst.scanString(v)
	case []byte:
		return dst.scanString(string(v))
	default:
		return cannotScan(src, (*Time)(nil))
	}
}

func (dst *Time) scanString(s string) error {
	d, err := parseClickHouseTime(s)
	if err != nil {
		return err
	}
	*dst = Time{Duration: d, Valid: true}
	return nil
}

func (src Time) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	if src.Duration > maxClickHouseTime || src.Duration < -maxClickHouseTime {
		return nil, fmt.Errorf("%w: %s does not fit in %s", ErrOutOfRange, src.Duration, TypeTime)
	}
	return formatClickHouseTime(src.Duration), nil
}

func (src Time) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if src.Duration > maxClickHouseTime || src.Duration < -maxClickHouseTime {
		return nil, fmt.Errorf("%w: %s does not fit in %s", ErrOutOfRange, src.Duration, TypeTime)
	}
	return json.Marshal(formatClickHouseTime(src.Duration))
}

func (dst *Time) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Time{}
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	return dst.scanString(s)
}

func (src Time) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	if src.Duration > maxClickHouseTime || src.Duration < -maxClickHouseTime {
		return "", fmt.Errorf("%w: %s does not fit in %s", ErrOutOfRange, src.Duration, TypeTime)
	}
	return quoteLiteral(formatClickHouseTime(src.Duration)), nil
}

func (src Time) keyString() string {
	if !src.Valid {
		return "null"
	}
	return formatClickHouseTime(src.Duration)
}

func parseClickHouseTime(s string) (time.Duration, error) {
	raw := s
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("%w: empty literal", ErrInvalidTime)
	}
	neg := false
	switch s[0] {
	case '-':
		neg = true
		s = s[1:]
	case '+':
		s = s[1:]
	}
	frac := ""
	hasFrac := false
	if i := strings.IndexByte(s, '.'); i >= 0 {
		frac = s[i+1:]
		hasFrac = true
		s = s[:i]
	}
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidTime, raw)
	}
	hours, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || hours < 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidTime, raw)
	}
	minutes, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || minutes < 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidTime, raw)
	}
	seconds, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || seconds < 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidTime, raw)
	}
	var nanos int64
	if hasFrac {
		if frac == "" || len(frac) > 9 {
			return 0, fmt.Errorf("%w: %q", ErrInvalidTime, raw)
		}
		for i := 0; i < len(frac); i++ {
			if frac[i] < '0' || frac[i] > '9' {
				return 0, fmt.Errorf("%w: %q", ErrInvalidTime, raw)
			}
		}
		padded := frac + strings.Repeat("0", 9-len(frac))
		nanos, err = strconv.ParseInt(padded, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("%w: %q", ErrInvalidTime, raw)
		}
	}
	d := time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute +
		time.Duration(seconds)*time.Second + time.Duration(nanos)*time.Nanosecond
	if d > maxClickHouseTime {
		return 0, fmt.Errorf("%w: %q is outside the %s range", ErrInvalidTime, raw, TypeTime)
	}
	if neg {
		d = -d
	}
	return d, nil
}

func formatClickHouseTime(d time.Duration) string {
	sign := ""
	if d < 0 {
		sign = "-"
		d = -d
	}
	hours := d / time.Hour
	d -= hours * time.Hour
	minutes := d / time.Minute
	d -= minutes * time.Minute
	seconds := d / time.Second
	nanos := int64((d - seconds*time.Second) / time.Nanosecond)
	out := fmt.Sprintf("%s%02d:%02d:%02d", sign, hours, minutes, seconds)
	if nanos != 0 {
		frac := fmt.Sprintf("%09d", nanos)
		frac = strings.TrimRight(frac, "0")
		out += "." + frac
	}
	return out
}
