package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

// rawBare is an unquoted token produced by the ClickHouse literal parser.
type rawBare string

// literalMapEntry is one key/value pair of a parsed map or JSON object. Keys
// keep their original order, which is significant for ClickHouse Map values.
type literalMapEntry struct {
	Key   any
	Value any
}

// literalMap is an ordered map literal.
type literalMap []literalMapEntry

type literalParser struct {
	s string
	i int
}

// parseLiteral parses a ClickHouse text literal into a generic tree of raw
// values: string for quoted strings, rawBare for unquoted tokens, []any for
// arrays and tuples, literalMap for maps and nil for NULL.
func parseLiteral(s string) (any, error) {
	p := &literalParser{s: s}
	v, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	p.skipSpace()
	if p.i != len(p.s) {
		return nil, fmt.Errorf("%w: unexpected trailing data in %q", ErrInvalidComposite, s)
	}
	return v, nil
}

func (p *literalParser) skipSpace() {
	for p.i < len(p.s) {
		switch p.s[p.i] {
		case ' ', '\t', '\r', '\n':
			p.i++
		default:
			return
		}
	}
}

func (p *literalParser) parseValue() (any, error) {
	p.skipSpace()
	if p.i >= len(p.s) {
		return nil, fmt.Errorf("%w: unexpected end of literal", ErrInvalidComposite)
	}
	switch p.s[p.i] {
	case '[':
		p.i++
		return p.parseList(']')
	case '(':
		p.i++
		return p.parseList(')')
	case '{':
		p.i++
		return p.parseMap()
	case '\'', '"', '`':
		q := p.s[p.i]
		p.i++
		return p.parseQuoted(q)
	default:
		return p.parseBare()
	}
}

func (p *literalParser) parseList(close byte) ([]any, error) {
	items := make([]any, 0)
	for {
		p.skipSpace()
		if p.i >= len(p.s) {
			return nil, fmt.Errorf("%w: unterminated list", ErrInvalidComposite)
		}
		if p.s[p.i] == close {
			p.i++
			return items, nil
		}
		v, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		items = append(items, v)
		p.skipSpace()
		if p.i >= len(p.s) {
			return nil, fmt.Errorf("%w: unterminated list", ErrInvalidComposite)
		}
		switch p.s[p.i] {
		case ',':
			p.i++
		case close:
			p.i++
			return items, nil
		default:
			return nil, fmt.Errorf("%w: expected %q in list", ErrInvalidComposite, close)
		}
	}
}

func (p *literalParser) parseMap() (literalMap, error) {
	entries := make(literalMap, 0)
	for {
		p.skipSpace()
		if p.i >= len(p.s) {
			return nil, fmt.Errorf("%w: unterminated map", ErrInvalidComposite)
		}
		if p.s[p.i] == '}' {
			p.i++
			return entries, nil
		}
		key, err := p.parseMapKey()
		if err != nil {
			return nil, err
		}
		p.skipSpace()
		if p.i >= len(p.s) || p.s[p.i] != ':' {
			return nil, fmt.Errorf("%w: expected ':' in map", ErrInvalidComposite)
		}
		p.i++
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		entries = append(entries, literalMapEntry{Key: key, Value: val})
		p.skipSpace()
		if p.i >= len(p.s) {
			return nil, fmt.Errorf("%w: unterminated map", ErrInvalidComposite)
		}
		switch p.s[p.i] {
		case ',':
			p.i++
		case '}':
			p.i++
			return entries, nil
		default:
			return nil, fmt.Errorf("%w: expected ',' or '}' in map", ErrInvalidComposite)
		}
	}
}

func (p *literalParser) parseMapKey() (any, error) {
	p.skipSpace()
	if p.i >= len(p.s) {
		return nil, fmt.Errorf("%w: unexpected end of map key", ErrInvalidComposite)
	}
	switch p.s[p.i] {
	case '\'', '"', '`':
		q := p.s[p.i]
		p.i++
		return p.parseQuoted(q)
	case '[', '(', '{':
		return p.parseValue()
	default:
		start := p.i
		for p.i < len(p.s) {
			c := p.s[p.i]
			if c == ':' || c == ',' || c == '}' || c == ' ' || c == '\t' || c == '\r' || c == '\n' {
				break
			}
			p.i++
		}
		if p.i == start {
			return nil, fmt.Errorf("%w: empty map key", ErrInvalidComposite)
		}
		return rawBare(p.s[start:p.i]), nil
	}
}

func (p *literalParser) parseQuoted(q byte) (string, error) {
	var b strings.Builder
	for p.i < len(p.s) {
		c := p.s[p.i]
		p.i++
		if c == q {
			if p.i < len(p.s) && p.s[p.i] == q {
				p.i++
				b.WriteByte(q)
				continue
			}
			return b.String(), nil
		}
		if c != '\\' {
			b.WriteByte(c)
			continue
		}
		if p.i >= len(p.s) {
			return "", fmt.Errorf("%w: unterminated escape", ErrInvalidComposite)
		}
		e := p.s[p.i]
		p.i++
		switch e {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case '0':
			b.WriteByte(0)
		case 'u':
			if p.i+4 > len(p.s) {
				return "", fmt.Errorf("%w: invalid unicode escape", ErrInvalidComposite)
			}
			hex := p.s[p.i : p.i+4]
			p.i += 4
			cp, err := strconv.ParseUint(hex, 16, 32)
			if err != nil {
				return "", fmt.Errorf("%w: invalid unicode escape", ErrInvalidComposite)
			}
			b.WriteString(string(rune(cp)))
		default:
			b.WriteByte(e)
		}
	}
	return "", fmt.Errorf("%w: unterminated quoted string", ErrInvalidComposite)
}

func (p *literalParser) parseBare() (any, error) {
	start := p.i
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' ||
			c == ',' || c == ']' || c == ')' || c == '}' || c == '[' || c == '(' || c == '{' {
			break
		}
		p.i++
	}
	if p.i == start {
		return nil, fmt.Errorf("%w: unexpected character %q", ErrInvalidComposite, p.s[p.i])
	}
	token := p.s[start:p.i]
	if strings.EqualFold(token, "NULL") {
		return nil, nil
	}
	return rawBare(token), nil
}

// decodeInto scans a generic source value into *dst. It first delegates to
// database/sql.Scanner, then falls back to common Go primitive kinds.
func decodeInto[T any](src any, dst *T) error {
	if b, ok := src.(rawBare); ok {
		src = string(b)
	}
	if src == nil {
		var zero T
		*dst = zero
		return nil
	}
	if dst == nil {
		return fmt.Errorf("%w: nil destination", ErrCannotScan)
	}
	elem := reflect.ValueOf(dst).Elem()
	if elem.IsValid() && elem.Type().Kind() == reflect.Interface {
		if elem.NumMethod() == 0 {
			v := rawToAny(src)
			if v == nil {
				elem.SetZero()
			} else {
				elem.Set(reflect.ValueOf(v))
			}
			return nil
		}
	}
	if elem.IsValid() && elem.Type().Kind() != reflect.Interface {
		srcVal := reflect.ValueOf(src)
		if srcVal.IsValid() && srcVal.Type().AssignableTo(elem.Type()) {
			elem.Set(srcVal)
			return nil
		}
	}
	if s, ok := any(dst).(interface{ Scan(any) error }); ok {
		return s.Scan(src)
	}
	return decodePrimitive(src, elem)
}

func decodePrimitive(src any, dst reflect.Value) error {
	if !dst.CanSet() {
		return fmt.Errorf("%w: destination is not settable", ErrCannotScan)
	}
	if src == nil {
		dst.SetZero()
		return nil
	}
	kind := dst.Kind()
	if kind == reflect.Interface {
		dst.Set(reflect.ValueOf(rawToAny(src)))
		return nil
	}
	if dst.Type() == reflect.TypeOf(time.Time{}) {
		if t, ok := src.(time.Time); ok {
			dst.Set(reflect.ValueOf(t))
			return nil
		}
	}
	switch kind {
	case reflect.String:
		v, ok := src.(string)
		if !ok {
			if b, ok := src.([]byte); ok {
				v = string(b)
			} else {
				return cannotScan(src, dst.Addr().Interface())
			}
		}
		dst.SetString(v)
		return nil
	case reflect.Bool:
		v, _, err := coerceBool(src)
		if err != nil {
			return err
		}
		dst.SetBool(v)
		return nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v, _, err := coerceInt64(src)
		if err != nil {
			return err
		}
		if dst.OverflowInt(v) {
			return fmt.Errorf("%w: %d does not fit in %s", ErrOutOfRange, v, dst.Type())
		}
		dst.SetInt(v)
		return nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v, _, err := coerceUint64(src)
		if err != nil {
			return err
		}
		if dst.OverflowUint(v) {
			return fmt.Errorf("%w: %d does not fit in %s", ErrOutOfRange, v, dst.Type())
		}
		dst.SetUint(v)
		return nil
	case reflect.Float32, reflect.Float64:
		v, _, err := coerceFloat64(src)
		if err != nil {
			return err
		}
		if dst.OverflowFloat(v) {
			return fmt.Errorf("%w: %v does not fit in %s", ErrOutOfRange, v, dst.Type())
		}
		dst.SetFloat(v)
		return nil
	case reflect.Slice:
		if dst.Type().Elem().Kind() == reflect.Uint8 {
			switch v := src.(type) {
			case []byte:
				dst.SetBytes(cloneBytes(v))
				return nil
			case string:
				dst.SetBytes([]byte(v))
				return nil
			}
		}
	}
	return cannotScan(src, dst.Addr().Interface())
}

// decodeJSONInto decodes raw JSON data into *dst.
func decodeJSONInto[T any](data []byte, dst *T) error {
	return json.Unmarshal(data, dst)
}

// parseListSource converts a driver value into a list of raw elements.
func parseListSource(src any) (items []any, isNull bool, err error) {
	if src == nil {
		return nil, true, nil
	}
	if b, ok := src.(rawBare); ok {
		src = string(b)
	}
	switch v := src.(type) {
	case string:
		raw, err := parseLiteral(v)
		if err != nil {
			return nil, false, err
		}
		if raw == nil {
			return nil, true, nil
		}
		list, ok := raw.([]any)
		if !ok {
			return nil, false, fmt.Errorf("%w: expected list literal", ErrInvalidComposite)
		}
		return list, false, nil
	case []byte:
		return parseListSource(string(v))
	case []any:
		return v, false, nil
	case literalMap:
		list := make([]any, 0, len(v))
		for _, e := range v {
			list = append(list, e.Value)
		}
		return list, false, nil
	}
	rv := reflect.ValueOf(src)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil, true, nil
		}
		rv = rv.Elem()
	}
	if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
		list := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			list[i] = rv.Index(i).Interface()
		}
		return list, false, nil
	}
	return nil, false, cannotScan(src, (*[]any)(nil))
}

// parseMapSource converts a driver value into ordered key/value entries.
func parseMapSource(src any) (entries []literalMapEntry, isNull bool, err error) {
	if src == nil {
		return nil, true, nil
	}
	if b, ok := src.(rawBare); ok {
		src = string(b)
	}
	switch v := src.(type) {
	case string:
		raw, err := parseLiteral(v)
		if err != nil {
			return nil, false, err
		}
		if raw == nil {
			return nil, true, nil
		}
		m, ok := raw.(literalMap)
		if !ok {
			return nil, false, fmt.Errorf("%w: expected map literal", ErrInvalidComposite)
		}
		return []literalMapEntry(m), false, nil
	case []byte:
		return parseMapSource(string(v))
	case literalMap:
		return []literalMapEntry(v), false, nil
	case []literalMapEntry:
		return v, false, nil
	}
	rv := reflect.ValueOf(src)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil, true, nil
		}
		rv = rv.Elem()
	}
	if rv.Kind() == reflect.Map {
		entries = make([]literalMapEntry, 0, rv.Len())
		iter := rv.MapRange()
		for iter.Next() {
			entries = append(entries, literalMapEntry{Key: iter.Key().Interface(), Value: iter.Value().Interface()})
		}
		return entries, false, nil
	}
	return nil, false, cannotScan(src, (*literalMap)(nil))
}

// literalValuer is implemented by clickhousex scalar types to render their
// ClickHouse text literal representation.
type literalValuer interface {
	clickHouseLiteral() (string, error)
}

// encodeLiteral encodes a value as a ClickHouse text literal.
func encodeLiteral(v any) (string, error) {
	if v == nil {
		return "NULL", nil
	}
	if lv, ok := v.(literalValuer); ok {
		return lv.clickHouseLiteral()
	}
	if val, ok := v.(driver.Valuer); ok {
		dv, err := val.Value()
		if err != nil {
			return "", err
		}
		return encodeDriverLiteral(dv)
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return "NULL", nil
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Bool:
		if rv.Bool() {
			return "1", nil
		}
		return "0", nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(rv.Uint(), 10), nil
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(rv.Float(), 'g', -1, 64), nil
	case reflect.String:
		return quoteLiteral(rv.String()), nil
	case reflect.Slice, reflect.Array:
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			return quoteLiteral(string(rv.Bytes())), nil
		}
		parts := make([]string, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			s, err := encodeLiteral(rv.Index(i).Interface())
			if err != nil {
				return "", err
			}
			parts[i] = s
		}
		return "[" + strings.Join(parts, ",") + "]", nil
	case reflect.Map:
		keys := rv.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return fmt.Sprint(keys[i].Interface()) < fmt.Sprint(keys[j].Interface()) })
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			ks, err := encodeLiteral(k.Interface())
			if err != nil {
				return "", err
			}
			vs, err := encodeLiteral(rv.MapIndex(k).Interface())
			if err != nil {
				return "", err
			}
			parts = append(parts, ks+":"+vs)
		}
		return "{" + strings.Join(parts, ",") + "}", nil
	default:
		return "", fmt.Errorf("%w: cannot encode %T as ClickHouse literal", ErrInvalidComposite, v)
	}
}

func encodeDriverLiteral(v any) (string, error) {
	switch x := v.(type) {
	case nil:
		return "NULL", nil
	case bool:
		if x {
			return "1", nil
		}
		return "0", nil
	case int64:
		return strconv.FormatInt(x, 10), nil
	case uint64:
		return strconv.FormatUint(x, 10), nil
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64), nil
	case string:
		return quoteLiteral(x), nil
	case []byte:
		return quoteLiteral(string(x)), nil
	case time.Time:
		return quoteLiteral(x.Format("2006-01-02 15:04:05.999999999")), nil
	default:
		return encodeLiteral(v)
	}
}

// encodeDriverValue converts a generic value to a legal driver.Value.
func encodeDriverValue(v any) (driver.Value, error) {
	if v == nil {
		return nil, nil
	}
	if val, ok := v.(driver.Valuer); ok {
		return val.Value()
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil, nil
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Bool:
		return rv.Bool(), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int(), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return rv.Uint(), nil
	case reflect.Float32, reflect.Float64:
		return rv.Float(), nil
	case reflect.String:
		return rv.String(), nil
	default:
		return encodeLiteral(v)
	}
}

func quoteLiteral(s string) string {
	var b strings.Builder
	b.WriteByte('\'')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\':
			b.WriteString(`\\`)
		case '\'':
			b.WriteString(`\'`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('\'')
	return b.String()
}

// rawToJSON converts a parsed raw tree to JSON bytes.
func rawToJSON(v any) ([]byte, error) {
	switch x := v.(type) {
	case nil:
		return []byte("null"), nil
	case string:
		return json.Marshal(x)
	case rawBare:
		tok := string(x)
		if json.Valid([]byte(tok)) && len(tok) > 0 {
			switch tok[0] {
			case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9', 't', 'f', 'n':
				return []byte(tok), nil
			}
		}
		return json.Marshal(tok)
	case []any:
		parts := make([]json.RawMessage, len(x))
		for i, item := range x {
			b, err := rawToJSON(item)
			if err != nil {
				return nil, err
			}
			parts[i] = b
		}
		return json.Marshal(parts)
	case literalMap:
		var b strings.Builder
		b.WriteByte('{')
		for i, e := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			kb, err := json.Marshal(rawKeyString(e.Key))
			if err != nil {
				return nil, err
			}
			vb, err := rawToJSON(e.Value)
			if err != nil {
				return nil, err
			}
			b.Write(kb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	default:
		return json.Marshal(v)
	}
}

func rawKeyString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case rawBare:
		return string(x)
	default:
		return fmt.Sprint(v)
	}
}

// rawToAny converts a parsed raw tree into ordinary Go values.
func rawToAny(v any) any {
	switch x := v.(type) {
	case nil:
		return nil
	case string:
		return x
	case rawBare:
		tok := string(x)
		if n, err := strconv.ParseInt(tok, 10, 64); err == nil {
			return n
		}
		if f, err := strconv.ParseFloat(tok, 64); err == nil {
			return f
		}
		if b, err := strconv.ParseBool(tok); err == nil {
			return b
		}
		return tok
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = rawToAny(item)
		}
		return out
	case literalMap:
		out := make(map[string]any, len(x))
		for _, e := range x {
			out[rawKeyString(e.Key)] = rawToAny(e.Value)
		}
		return out
	default:
		return v
	}
}

func keyStringOf(v any) string {
	if v == nil {
		return "null"
	}
	if ks, ok := v.(interface{ keyString() string }); ok {
		return ks.keyString()
	}
	if val, ok := v.(driver.Valuer); ok {
		dv, err := val.Value()
		if err == nil {
			return keyStringOf(dv)
		}
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return "null"
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.String:
		return rv.String()
	case reflect.Bool:
		return strconv.FormatBool(rv.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(rv.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(rv.Float(), 'g', -1, 64)
	default:
		return fmt.Sprint(v)
	}
}

// scanIntoNew creates a new T and scans src into it. Used by generated
// Variant and Tuple helpers.
func scanIntoNew[T any](src any) (T, error) {
	var v T
	err := decodeInto(src, &v)
	return v, err
}
