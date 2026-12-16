package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
)

// scanText scans a driver value into a string field.
func scanText(src any, dst *string) (bool, error) {
	v, isNull, err := coerceString(src)
	if err != nil {
		return false, err
	}
	if isNull {
		*dst = ""
		return false, nil
	}
	*dst = v
	return true, nil
}

// unmarshalText parses a JSON string into a string field.
func unmarshalText(data []byte, dst *string) (bool, error) {
	if isJSONNull(data) {
		*dst = ""
		return false, nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return false, err
	}
	*dst = s
	return true, nil
}

// String represents a ClickHouse String value.
type String struct {
	// String is the text value.
	String string
	// Valid reports whether the value is not NULL.
	Valid bool
}

// FixedString represents a ClickHouse FixedString(N) value. ClickHouse pads
// shorter values with zero bytes when stored in a FixedString column. Since the
// Go value does not know N, FixedString is an alias of String and does not pad
// automatically.
type FixedString = String

// Scan implements the database/sql.Scanner interface.
func (dst *String) Scan(src any) error {
	valid, err := scanText(src, &dst.String)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

// Value implements the database/sql/driver.Valuer interface.
func (src String) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.String, nil
}

// MarshalJSON implements the encoding/json.Marshaler interface.
func (src String) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.String)
}

// UnmarshalJSON implements the encoding/json.Unmarshaler interface.
func (dst *String) UnmarshalJSON(data []byte) error {
	valid, err := unmarshalText(data, &dst.String)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src String) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return quoteLiteral(src.String), nil
}

func (src String) typeName() string { return TypeString }

func (src String) keyString() string {
	if !src.Valid {
		return "null"
	}
	return src.String
}
