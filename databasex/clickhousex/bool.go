package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"strconv"
)

// Bool represents a ClickHouse Bool value. Boolean is an alias of Bool.
type Bool struct {
	// Bool is the boolean value.
	Bool bool
	// Valid reports whether the value is not NULL.
	Valid bool
}

// Boolean is the ClickHouse Boolean alias for Bool.
type Boolean = Bool

// Scan implements the database/sql.Scanner interface.
func (dst *Bool) Scan(src any) error {
	v, isNull, err := coerceBool(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Bool{}
		return nil
	}
	*dst = Bool{Bool: v, Valid: true}
	return nil
}

// Value implements the database/sql/driver.Valuer interface.
func (src Bool) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.Bool, nil
}

// MarshalJSON implements the encoding/json.Marshaler interface.
func (src Bool) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.Bool)
}

// UnmarshalJSON implements the encoding/json.Unmarshaler interface.
func (dst *Bool) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Bool{}
		return nil
	}
	var v bool
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*dst = Bool{Bool: v, Valid: true}
	return nil
}

func (src Bool) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	if src.Bool {
		return "1", nil
	}
	return "0", nil
}

func (src Bool) typeName() string { return TypeBool }

func (src Bool) keyString() string {
	if !src.Valid {
		return "null"
	}
	return strconv.FormatBool(src.Bool)
}
