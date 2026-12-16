package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

const dateLayout = "2006-01-02"

var dateTimeLayouts = []string{
	"2006-01-02 15:04:05.999999999Z07:00",
	"2006-01-02 15:04:05Z07:00",
	"2006-01-02 15:04:05.999999999 -07:00",
	"2006-01-02 15:04:05 -07:00",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02 15:04:05",
	time.RFC3339Nano,
}

// Date represents a ClickHouse Date or Date32 value.
type Date struct {
	Time  time.Time
	Valid bool
}

// Date32 represents a ClickHouse Date32 value. It uses the same Go
// representation as Date.
type Date32 = Date

// ParseDate parses a date in the "2006-01-02" layout.
func ParseDate(s string) (Date, error) {
	t, err := time.ParseInLocation(dateLayout, s, time.UTC)
	if err != nil {
		return Date{}, fmt.Errorf("%w: %q", ErrInvalidTime, s)
	}
	return Date{Time: t, Valid: true}, nil
}

func (dst *Date) Scan(src any) error {
	v, isNull, err := coerceTime(src, dateLayout)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Date{}
		return nil
	}
	*dst = Date{Time: v, Valid: true}
	return nil
}

func (src Date) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.Time, nil
}

func (src Date) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.Time.Format(dateLayout))
}

func (dst *Date) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Date{}
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	t, err := time.ParseInLocation(dateLayout, s, time.UTC)
	if err != nil {
		return fmt.Errorf("%w: %q", ErrInvalidTime, s)
	}
	*dst = Date{Time: t, Valid: true}
	return nil
}

func (src Date) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return quoteLiteral(src.Time.Format(dateLayout)), nil
}

func (src Date) keyString() string {
	if !src.Valid {
		return "null"
	}
	return src.Time.Format(dateLayout)
}

// DateTime represents a ClickHouse DateTime or DateTime64 value. Values are
// represented as time.Time; sub-second digits up to nanosecond precision are
// preserved.
type DateTime struct {
	Time  time.Time
	Valid bool
}

// DateTime64 represents a ClickHouse DateTime64(precision[, timezone]) value.
type DateTime64 = DateTime

func scanDateTime(src any, dst *time.Time) (bool, error) {
	v, isNull, err := coerceTime(src, dateTimeLayouts...)
	if err != nil {
		return false, err
	}
	if isNull {
		*dst = time.Time{}
		return false, nil
	}
	*dst = v
	return true, nil
}

func (dst *DateTime) Scan(src any) error {
	valid, err := scanDateTime(src, &dst.Time)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src DateTime) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.Time, nil
}

func (src DateTime) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.Time.Format(time.RFC3339Nano))
}

func (dst *DateTime) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = DateTime{}
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	t, isNull, err := parseTimeString(s, dateTimeLayouts...)
	if err != nil {
		return err
	}
	if isNull {
		*dst = DateTime{}
		return nil
	}
	*dst = DateTime{Time: t, Valid: true}
	return nil
}

func (src DateTime) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return quoteLiteral(src.Time.Format("2006-01-02 15:04:05.999999999")), nil
}

func (src DateTime) keyString() string {
	if !src.Valid {
		return "null"
	}
	return src.Time.Format(time.RFC3339Nano)
}
