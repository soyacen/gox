// Package clickhousex provides nullable Go representations for the ClickHouse
// data types.
//
// The package follows the conventions of databasex/mysqlx: every type carries
// a Valid flag distinguishing SQL NULL from the zero value, implements
// database/sql.Scanner and database/sql/driver.Valuer, and implements
// encoding/json Marshaler and Unmarshaler.
//
// Composite types are generic so element and field types are checked at
// compile time:
//
//	Array[T]                 // Array(T)
//	Map[K, V]                // Map(K, V)
//	Tuple1[T1] ... Tuple16   // Tuple(T1, ...)
//	Variant1[T1] ...         // Variant(T1, ...)
//	Dynamic[T]               // Dynamic
//	JSON[T]                  // JSON decoded into T
//	QBit[T]                  // QBit(element_type, dimension[, stride])
//	SimpleAggregateFunction[T]
//	Set[T]
//	Nested[T]                // alias for Array[T]
//
// Every scalar and composite type can be NULL through its Valid field. The
// Nullable(T) and LowCardinality(T) modifiers therefore do not need separate
// Go types: Nullable(T) maps to T with Valid=false for NULL, and
// LowCardinality(T) is transparent and also maps to T.
//
// AggregateFunction states are opaque binary values and are represented by the
// non-generic AggregateFunction type. Dynamic is inherently heterogeneous; use
// Dynamic[VariantN[...]] for type-safe heterogeneous columns or Dynamic[any]
// for truly arbitrary values.
//
// Scalar type mapping:
//
//	Go             ClickHouse
//	Bool           Bool, Boolean
//	Int8..Int64    Int8..Int64
//	UInt8..UInt64  UInt8..UInt64
//	Int128/256/512 Int128, Int256, Int512 (*big.Int)
//	UInt128/256/512 UInt128, UInt256, UInt512 (*big.Int)
//	Float32/64     Float32, Float64
//	BFloat16       BFloat16
//	Decimal        Decimal, Decimal32/64/128/256/512
//	String         String, FixedString
//	Date           Date, Date32
//	DateTime       DateTime, DateTime64
//	Time           Time, Time64
//	IPv4, IPv6     IPv4, IPv6 (net/netip)
//	UUID           UUID (standard library uuid)
//	Enum           Enum, Enum8, Enum16
//	Point, Ring, LineString, MultiLineString, Polygon, MultiPolygon,
//	MultiPoint, Geometry
//	Interval       Interval and Interval<Unit> special types
//	AggregateFunction, SimpleAggregateFunction
//	Expression, Nothing, Set
package clickhousex
