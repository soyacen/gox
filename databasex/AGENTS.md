# databasex AGENTS.md

## OVERVIEW

Database utility cluster: MySQL and ClickHouse data types, pagination, SQL injection detection, and unsafe SQL string building.

## STRUCTURE

```
databasex/
├── clickhousex/   # ClickHouse data types: scalar wrappers + generic composite types (Nullable semantics via Valid)
├── mysqlx/        # MySQL data types modeled after pgx/v5/pgtype (nullable types, Scanner/Valuer/JSON)
├── pagex/         # Pagination: Page struct, Option pattern, protobuf bridge
├── sqls/          # SQL injection detection via regex pattern matching
└── unsafesql/     # SQL query string builder (fluent API, Must* panic variants)
```

`mysqlx` and `clickhousex` require Go 1.27: both UUID types are backed by the
standard library `uuid` package added in that release.

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| Add a MySQL type | `mysqlx/<family>.go` | Struct with `Valid bool` + Scan/Value/MarshalJSON/UnmarshalJSON |
| Add a ClickHouse type | `clickhousex/<family>.go` | Struct with `Valid bool` + Scan/Value/MarshalJSON/UnmarshalJSON |
| Add a ClickHouse generic type | `clickhousex/array.go`/`map.go`/`qbit.go`/`set.go` | Generic type + shared `decodeInto`/`encodeLiteral` helpers |
| Change ClickHouse literal parsing | `clickhousex/literal.go` | `parseLiteral`, `decodeInto`, `encodeLiteral` |
| Add a MySQL type name | `mysqlx/types.go` | `Type*` string constants |
| Change scan source coercion | `mysqlx/scan.go` | `coerce*` helpers + generic `scanSigned`/`scanUnsigned` |
| Change UUID handling | `mysqlx/uuid.go` | Wraps stdlib `uuid.UUID`; `Value()` writes CHAR(36), `Bin()` writes BINARY(16) |
| Change IP handling | `mysqlx/ip.go` | Wraps `net/netip`; `IP` reads text, packed and INET_ATON sources |
| Add a pagination field | `pagex/page.go` | Add to struct + getter + Option func + proto |
| Change SQL injection rules | `sqls/sql_injection.go` | Two regexes: syntax + comment patterns |
| Add SQL operator | `unsafesql/sql.go` | Add safe + Must* pair; no abstraction exists |
| Store page in context | `pagex/context.go` | `NewContext` / `FromContext` with private key |

## CONVENTIONS

- **Option pattern**: `Option func(p *Page)` in pagex; functional options for Page construction
- **Dual API**: Every unsafesql operator has safe (skip empty) + `Must*` (panic) variant
- **Protobuf bridge**: `Page.AsProto()` / `FromProto()` with `timestamppb` conversion
- **sync.Once guard**: `Page.SetTotal` uses `totalOnce` to prevent double-write
- **Context storage**: Private `key struct{}` for context value storage
- **Cross-package dep**: `sqls` imports `stringx.IsBlank` for blank check
- **Nullable MySQL types**: Every mysqlx type carries `Valid bool`, implements `sql.Scanner`/`driver.Valuer` and JSON, and NULL maps to the zero value
- **Aliases over repetition**: Same-representation MySQL variants are type aliases (`type Char = Text`, `type LineString = Geometry`) to avoid the unsafe-ql style duplication
- **Generics for shared logic**: mysqlx integer logic lives in `scanSigned`/`scanUnsigned`/`signedValue`/`marshalSignedJSON` rather than per-type copies
- **Standard library first**: mysqlx and clickhousex reuse stdlib types where they exist (`uuid.UUID`, `netip.Addr`/`Prefix`/`AddrPort`, `time.Time`, `math/big.Int`) instead of reimplementing them
- **Nullable ClickHouse types**: Every clickhousex type carries `Valid bool`; `Nullable(T)` maps to `T` with `Valid=false`, and `LowCardinality(T)` maps transparently to `T`
- **Generic ClickHouse containers**: `Array[T]`, `Map[K,V]`, `TupleN`, `VariantN`, `JSON[T]`, `Dynamic[T]`, `QBit[T]`, `SimpleAggregateFunction[T]`, `Set[T]` provide compile-time element typing; `Nested[T]` aliases `Array[T]`; `Geometry` aliases `Variant7[...]`
- **ClickHouse complex literals**: composite `Value()` returns ClickHouse text literal strings (legal `driver.Value`), while JSON methods use native JSON shapes; `AggregateFunction` states are opaque bytes and `Dynamic` is generic over a user-chosen type

## ANTI-PATTERNS

- `unsafesql/sql.go` repeats same pattern 30+ times with zero abstraction
- `sqls/context.go` is entirely commented-out dead code
- `unsafesql` is truly unsafe: string concatenation, no parameterization
- `pagex` pageNum is 1-based; offset calculated as `(pageNum-1)*pageSize`
- `CheckSqlInjection` regex may have false positives/negatives
- `mysqlx.Geometry` keeps raw WKB bytes and does not decode geometry primitives; only `Point` is fully decoded
- `mysqlx` has no `Codec`/`Map` registry (unlike pgtype); types are used directly with `database/sql`
- `mysqlx.UUID` scanning guesses the storage form: a 16 byte `[]byte` is read as BINARY(16), anything else as text. A CHAR(36) column is the only unambiguous choice
- MySQL has no native UUID type, so `mysqlx.TypeUUID` is MariaDB-only; MySQL users need CHAR(36) or BINARY(16)
- `mysqlx.IP` scanning guesses the storage form too: a 4 or 16 byte `[]byte` is read as packed INET6_ATON bytes unless it is printable text that parses as an address. `IPPrefix` and `IPPort` are always text, because their shortest literals ("::/0") are 4 bytes
- MySQL has no native IP type either, so no `Type*` constant exists for `IP`, `IPPrefix` or `IPPort`; use VARCHAR(45)/VARCHAR(49)/VARCHAR(53), VARBINARY(16) or INT UNSIGNED

- ClickHouse `Tuple`/`Variant` arities are generated up to 16; larger arities need adding generated types
- `clickhousex` type parameters (Decimal precision/scale, DateTime64 precision/timezone, FixedString length, QBit dimension/stride) are not available from `database/sql` metadata and are only partially represented as optional value fields
- ClickHouse `Variant` scanning tries alternatives in declaration order when the driver source carries no type tag, so same-shaped alternatives can be ambiguous
- ClickHouse `Map` JSON encoding is an object and therefore cannot faithfully represent duplicate keys; use the `Entries` slice for full fidelity
- `clickhousex.Dynamic` cannot be statically typed per row; use `Dynamic[VariantN[...]]` for heterogeneous columns
