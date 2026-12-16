package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// Expression represents a ClickHouse Expression value, used for lambdas in
// higher-order functions.
type Expression struct {
	Expr  string
	Valid bool
}

func (dst *Expression) Scan(src any) error {
	valid, err := scanText(src, &dst.Expr)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src Expression) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.Expr, nil
}

func (src Expression) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(src.Expr)
}

func (dst *Expression) UnmarshalJSON(data []byte) error {
	valid, err := unmarshalText(data, &dst.Expr)
	if err != nil {
		return err
	}
	dst.Valid = valid
	return nil
}

func (src Expression) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return quoteLiteral(src.Expr), nil
}

func (src Expression) keyString() string {
	if !src.Valid {
		return "null"
	}
	return src.Expr
}

// Nothing represents the ClickHouse Nothing special data type. It can only
// hold NULL/empty values.
type Nothing struct {
	Valid bool
}

func (dst *Nothing) Scan(src any) error {
	if src != nil {
		return fmt.Errorf("%w: Nothing cannot hold a non-NULL value", ErrInvalidValue)
	}
	*dst = Nothing{}
	return nil
}

func (src Nothing) Value() (driver.Value, error) { return nil, nil }

func (src Nothing) MarshalJSON() ([]byte, error) { return []byte("null"), nil }

func (dst *Nothing) UnmarshalJSON(data []byte) error {
	if !isJSONNull(data) {
		return fmt.Errorf("%w: Nothing cannot hold a non-NULL value", ErrInvalidValue)
	}
	*dst = Nothing{}
	return nil
}

func (src Nothing) clickHouseLiteral() (string, error) { return "NULL", nil }

func (src Nothing) keyString() string { return "null" }
