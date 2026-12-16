package clickhousex

// ClickHouse data type names. The constants can be used when building DDL
// statements or when mapping driver metadata to Go types.
const (
	// TypeBool is the ClickHouse Bool type name.
	TypeBool = "Bool"
	// TypeBoolean is the ClickHouse Boolean alias.
	TypeBoolean = "Boolean"

	// TypeInt8 is the ClickHouse Int8 type name.
	TypeInt8 = "Int8"
	// TypeInt16 is the ClickHouse Int16 type name.
	TypeInt16 = "Int16"
	// TypeInt32 is the ClickHouse Int32 type name.
	TypeInt32 = "Int32"
	// TypeInt64 is the ClickHouse Int64 type name.
	TypeInt64 = "Int64"
	// TypeInt128 is the ClickHouse Int128 type name.
	TypeInt128 = "Int128"
	// TypeInt256 is the ClickHouse Int256 type name.
	TypeInt256 = "Int256"
	// TypeInt512 is the ClickHouse Int512 type name.
	TypeInt512 = "Int512"
	// TypeUInt8 is the ClickHouse UInt8 type name.
	TypeUInt8 = "UInt8"
	// TypeUInt16 is the ClickHouse UInt16 type name.
	TypeUInt16 = "UInt16"
	// TypeUInt32 is the ClickHouse UInt32 type name.
	TypeUInt32 = "UInt32"
	// TypeUInt64 is the ClickHouse UInt64 type name.
	TypeUInt64 = "UInt64"
	// TypeUInt128 is the ClickHouse UInt128 type name.
	TypeUInt128 = "UInt128"
	// TypeUInt256 is the ClickHouse UInt256 type name.
	TypeUInt256 = "UInt256"
	// TypeUInt512 is the ClickHouse UInt512 type name.
	TypeUInt512 = "UInt512"

	// TypeFloat32 is the ClickHouse Float32 type name.
	TypeFloat32 = "Float32"
	// TypeFloat64 is the ClickHouse Float64 type name.
	TypeFloat64 = "Float64"
	// TypeBFloat16 is the ClickHouse BFloat16 type name.
	TypeBFloat16 = "BFloat16"

	// TypeDecimal is the ClickHouse Decimal type name.
	TypeDecimal = "Decimal"
	// TypeDecimal32 is the ClickHouse Decimal32 type name.
	TypeDecimal32 = "Decimal32"
	// TypeDecimal64 is the ClickHouse Decimal64 type name.
	TypeDecimal64 = "Decimal64"
	// TypeDecimal128 is the ClickHouse Decimal128 type name.
	TypeDecimal128 = "Decimal128"
	// TypeDecimal256 is the ClickHouse Decimal256 type name.
	TypeDecimal256 = "Decimal256"
	// TypeDecimal512 is the ClickHouse Decimal512 type name.
	TypeDecimal512 = "Decimal512"

	// TypeString is the ClickHouse String type name.
	TypeString = "String"
	// TypeFixedString is the ClickHouse FixedString type name.
	TypeFixedString = "FixedString"

	// TypeDate is the ClickHouse Date type name.
	TypeDate = "Date"
	// TypeDate32 is the ClickHouse Date32 type name.
	TypeDate32 = "Date32"
	// TypeDateTime is the ClickHouse DateTime type name.
	TypeDateTime = "DateTime"
	// TypeDateTime64 is the ClickHouse DateTime64 type name.
	TypeDateTime64 = "DateTime64"
	// TypeTime is the ClickHouse Time type name.
	TypeTime = "Time"
	// TypeTime64 is the ClickHouse Time64 type name.
	TypeTime64 = "Time64"

	// TypeIPv4 is the ClickHouse IPv4 type name.
	TypeIPv4 = "IPv4"
	// TypeIPv6 is the ClickHouse IPv6 type name.
	TypeIPv6 = "IPv6"

	// TypeArray is the ClickHouse Array type name.
	TypeArray = "Array"
	// TypeTuple is the ClickHouse Tuple type name.
	TypeTuple = "Tuple"
	// TypeMap is the ClickHouse Map type name.
	TypeMap = "Map"
	// TypeNested is the ClickHouse Nested type name.
	TypeNested = "Nested"

	// TypeJSON is the ClickHouse JSON type name.
	TypeJSON = "JSON"
	// TypeDynamic is the ClickHouse Dynamic type name.
	TypeDynamic = "Dynamic"
	// TypeVariant is the ClickHouse Variant type name.
	TypeVariant = "Variant"

	// TypeNullable is the ClickHouse Nullable modifier name.
	TypeNullable = "Nullable"
	// TypeLowCardinality is the ClickHouse LowCardinality modifier name.
	TypeLowCardinality = "LowCardinality"

	// TypeUUID is the ClickHouse UUID type name.
	TypeUUID = "UUID"
	// TypeEnum is the ClickHouse Enum type name.
	TypeEnum = "Enum"
	// TypeEnum8 is the ClickHouse Enum8 type name.
	TypeEnum8 = "Enum8"
	// TypeEnum16 is the ClickHouse Enum16 type name.
	TypeEnum16 = "Enum16"

	// TypePoint is the ClickHouse Point type name.
	TypePoint = "Point"
	// TypeRing is the ClickHouse Ring type name.
	TypeRing = "Ring"
	// TypeLineString is the ClickHouse LineString type name.
	TypeLineString = "LineString"
	// TypeMultiLineString is the ClickHouse MultiLineString type name.
	TypeMultiLineString = "MultiLineString"
	// TypePolygon is the ClickHouse Polygon type name.
	TypePolygon = "Polygon"
	// TypeMultiPolygon is the ClickHouse MultiPolygon type name.
	TypeMultiPolygon = "MultiPolygon"
	// TypeMultiPoint is the ClickHouse MultiPoint type name.
	TypeMultiPoint = "MultiPoint"
	// TypeGeometry is the ClickHouse Geometry type name.
	TypeGeometry = "Geometry"

	// TypeQBit is the ClickHouse QBit type name.
	TypeQBit = "QBit"

	// TypeAggregateFunction is the ClickHouse AggregateFunction type name.
	TypeAggregateFunction = "AggregateFunction"
	// TypeSimpleAggregateFunction is the ClickHouse SimpleAggregateFunction
	// type name.
	TypeSimpleAggregateFunction = "SimpleAggregateFunction"

	// TypeExpression is the ClickHouse Expression type name.
	TypeExpression = "Expression"
	// TypeInterval is the ClickHouse Interval type name.
	TypeInterval = "Interval"
	// TypeIntervalNanosecond is the ClickHouse IntervalNanosecond type name.
	TypeIntervalNanosecond = "IntervalNanosecond"
	// TypeIntervalMicrosecond is the ClickHouse IntervalMicrosecond type name.
	TypeIntervalMicrosecond = "IntervalMicrosecond"
	// TypeIntervalMillisecond is the ClickHouse IntervalMillisecond type name.
	TypeIntervalMillisecond = "IntervalMillisecond"
	// TypeIntervalSecond is the ClickHouse IntervalSecond type name.
	TypeIntervalSecond = "IntervalSecond"
	// TypeIntervalMinute is the ClickHouse IntervalMinute type name.
	TypeIntervalMinute = "IntervalMinute"
	// TypeIntervalHour is the ClickHouse IntervalHour type name.
	TypeIntervalHour = "IntervalHour"
	// TypeIntervalDay is the ClickHouse IntervalDay type name.
	TypeIntervalDay = "IntervalDay"
	// TypeIntervalWeek is the ClickHouse IntervalWeek type name.
	TypeIntervalWeek = "IntervalWeek"
	// TypeIntervalMonth is the ClickHouse IntervalMonth type name.
	TypeIntervalMonth = "IntervalMonth"
	// TypeIntervalQuarter is the ClickHouse IntervalQuarter type name.
	TypeIntervalQuarter = "IntervalQuarter"
	// TypeIntervalYear is the ClickHouse IntervalYear type name.
	TypeIntervalYear = "IntervalYear"
	// TypeNothing is the ClickHouse Nothing type name.
	TypeNothing = "Nothing"
	// TypeSet is the ClickHouse Set type name.
	TypeSet = "Set"
)

// NullableType returns the ClickHouse type expression for Nullable(T).
func NullableType(typeName string) string {
	return TypeNullable + "(" + typeName + ")"
}

// LowCardinalityType returns the ClickHouse type expression for
// LowCardinality(T).
func LowCardinalityType(typeName string) string {
	return TypeLowCardinality + "(" + typeName + ")"
}
