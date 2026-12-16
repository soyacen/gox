package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
)

// Enum represents a ClickHouse Enum, Enum8 or Enum16 value. The Go type does
// not have access to the member list declared on the column, so values are not
// validated against it; ClickHouse rejects values outside the declared list.
type Enum struct {
	String string
	Valid  bool
}

// Enum8 is the ClickHouse Enum8 type.
type Enum8 = Enum

// Enum16 is the ClickHouse Enum16 type.
type Enum16 = Enum

func (dst *Enum) Scan(src any) error {
	valid, err := scanText(src, &dst.String)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src Enum) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.String, nil
}

func (src Enum) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.String)
}

func (dst *Enum) UnmarshalJSON(data []byte) error {
	valid, err := unmarshalText(data, &dst.String)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src Enum) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return quoteLiteral(src.String), nil
}

func (src Enum) keyString() string {
	if !src.Valid {
		return "null"
	}
	return src.String
}
