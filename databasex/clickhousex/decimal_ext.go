package clickhousex

// ClickHouse decimal width variants share the exact same Go representation.
type Decimal32 = Decimal

type Decimal64 = Decimal
type Decimal128 = Decimal
type Decimal256 = Decimal
type Decimal512 = Decimal

func (src Decimal) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return src.String(), nil
}

func (src Decimal) keyString() string {
	if !src.Valid {
		return "null"
	}
	return src.String()
}
