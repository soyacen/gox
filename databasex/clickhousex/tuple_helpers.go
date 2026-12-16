package clickhousex

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
)

func parseTupleSource(src any, names []string) ([]any, bool, error) {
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
		return rawToTupleItems(raw, names)
	case []byte:
		return parseTupleSource(string(v), names)
	case literalMap:
		return tupleItemsFromMap(v, names)
	case []literalMapEntry:
		return tupleItemsFromMap(literalMap(v), names)
	}
	rv := reflect.ValueOf(src)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil, true, nil
		}
		rv = rv.Elem()
	}
	if rv.Kind() == reflect.Map {
		m := make(literalMap, 0, rv.Len())
		iter := rv.MapRange()
		for iter.Next() {
			m = append(m, literalMapEntry{Key: iter.Key().Interface(), Value: iter.Value().Interface()})
		}
		return tupleItemsFromMap(m, names)
	}
	items, isNull, err := parseListSource(src)
	if err != nil {
		return nil, false, err
	}
	return items, isNull, nil
}

func rawToTupleItems(raw any, names []string) ([]any, bool, error) {
	if raw == nil {
		return nil, true, nil
	}
	switch v := raw.(type) {
	case []any:
		return v, false, nil
	case literalMap:
		return tupleItemsFromMap(v, names)
	default:
		return nil, false, fmt.Errorf("%w: expected tuple literal", ErrInvalidComposite)
	}
}

func tupleItemsFromMap(m literalMap, names []string) ([]any, bool, error) {
	items := make([]any, len(m))
	if len(names) == len(m) && allNamesSet(names) {
		for i, name := range names {
			found := false
			for _, e := range m {
				if keyStringOf(e.Key) == name {
					items[i] = e.Value
					found = true
					break
				}
			}
			if !found {
				return nil, false, fmt.Errorf("%w: missing tuple field %q", ErrInvalidComposite, name)
			}
		}
		return items, false, nil
	}
	for i, e := range m {
		items[i] = e.Value
	}
	return items, false, nil
}

func allNamesSet(names []string) bool {
	for _, n := range names {
		if n == "" {
			return false
		}
	}
	return len(names) > 0
}

func tupleObjectValues(data []byte, names []string, n int) ([]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return nil, fmt.Errorf("%w: expected JSON object", ErrInvalidComposite)
	}
	type kv struct {
		key string
		raw json.RawMessage
	}
	var kvs []kv
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := keyTok.(string)
		if !ok {
			return nil, fmt.Errorf("%w: object key must be a string", ErrInvalidComposite)
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		kvs = append(kvs, kv{key: key, raw: raw})
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if len(names) == n && allNamesSet(names) {
		out := make([]json.RawMessage, n)
		for i, name := range names {
			found := false
			for _, item := range kvs {
				if item.key == name {
					out[i] = item.raw
					found = true
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("%w: missing tuple field %q", ErrInvalidComposite, name)
			}
		}
		return out, nil
	}
	if len(kvs) != n {
		return nil, fmt.Errorf("%w: tuple has %d fields, got %d", ErrInvalidComposite, n, len(kvs))
	}
	out := make([]json.RawMessage, n)
	for i := range kvs {
		out[i] = kvs[i].raw
	}
	return out, nil
}
