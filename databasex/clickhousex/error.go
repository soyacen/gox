package clickhousex

import "errors"

// ErrCannotScan is returned when a value produced by a database driver cannot be
// scanned into the destination type.
var ErrCannotScan = errors.New("clickhousex: cannot scan value into destination")

// ErrOutOfRange is returned when a value does not fit into the range of the
// target ClickHouse type.
var ErrOutOfRange = errors.New("clickhousex: value out of range")

// ErrInvalidDecimal is returned when a value cannot be parsed as a ClickHouse
// Decimal literal.
var ErrInvalidDecimal = errors.New("clickhousex: invalid decimal")

// ErrInvalidTime is returned when a value cannot be parsed as a ClickHouse time
// or interval literal.
var ErrInvalidTime = errors.New("clickhousex: invalid time")

// ErrInvalidJSON is returned when a value cannot be parsed as a JSON document.
var ErrInvalidJSON = errors.New("clickhousex: invalid json")

// ErrInvalidUUID is returned when a value cannot be parsed as a UUID.
var ErrInvalidUUID = errors.New("clickhousex: invalid uuid")

// ErrInvalidIP is returned when a value cannot be parsed as an IPv4 or IPv6
// address.
var ErrInvalidIP = errors.New("clickhousex: invalid ip")

// ErrInvalidComposite is returned when a value cannot be parsed as a ClickHouse
// composite literal such as an Array, Tuple, Map or Variant.
var ErrInvalidComposite = errors.New("clickhousex: invalid composite value")

// ErrInvalidInterval is returned when a value cannot be parsed as a ClickHouse
// interval.
var ErrInvalidInterval = errors.New("clickhousex: invalid interval")

// ErrInvalidValue is returned when a value cannot be represented by a special
// ClickHouse type such as Nothing or Expression.
var ErrInvalidValue = errors.New("clickhousex: invalid value")
