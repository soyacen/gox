package clickhousex

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// MapEntry is one key/value pair of a ClickHouse Map.
type MapEntry[K, V any] struct {
	Key   K
	Value V
}

// Map represents a ClickHouse Map(K, V) value. ClickHouse maps are internally
// arrays of key/value tuples, so duplicate keys and insertion order are
// preserved in Entries.
type Map[K, V any] struct {
	Entries []MapEntry[K, V]
	Valid   bool
}

func (dst *Map[K, V]) Scan(src any) error {
	entries, isNull, err := parseMapSource(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Map[K, V]{}
		return nil
	}
	out := make([]MapEntry[K, V], len(entries))
	for i, e := range entries {
		if err := decodeInto(e.Key, &out[i].Key); err != nil {
			return fmt.Errorf("%w: key %d: %v", ErrInvalidComposite, i, err)
		}
		if err := decodeInto(e.Value, &out[i].Value); err != nil {
			return fmt.Errorf("%w: value %d: %v", ErrInvalidComposite, i, err)
		}
	}
	*dst = Map[K, V]{Entries: out, Valid: true}
	return nil
}

func (src Map[K, V]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, len(src.Entries))
	for i, e := range src.Entries {
		ks, err := encodeLiteral(e.Key)
		if err != nil {
			return "", err
		}
		vs, err := encodeLiteral(e.Value)
		if err != nil {
			return "", err
		}
		parts[i] = ks + ":" + vs
	}
	return "{" + strings.Join(parts, ",") + "}", nil
}

func (src Map[K, V]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Map[K, V]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	var b strings.Builder
	b.WriteByte('{')
	for i, e := range src.Entries {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, err := json.Marshal(keyStringOf(e.Key))
		if err != nil {
			return nil, err
		}
		vb, err := json.Marshal(e.Value)
		if err != nil {
			return nil, err
		}
		b.Write(kb)
		b.WriteByte(':')
		b.Write(vb)
	}
	b.WriteByte('}')
	return []byte(b.String()), nil
}

func (dst *Map[K, V]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Map[K, V]{}
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return fmt.Errorf("%w: expected JSON object for Map", ErrInvalidComposite)
	}
	var entries []MapEntry[K, V]
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := keyTok.(string)
		if !ok {
			return fmt.Errorf("%w: Map key must be a string", ErrInvalidComposite)
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return err
		}
		var entry MapEntry[K, V]
		kb, _ := json.Marshal(key)
		if err := decodeJSONInto(kb, &entry.Key); err != nil {
			if err2 := decodeInto(key, &entry.Key); err2 != nil {
				return err
			}
		}
		if err := decodeJSONInto(raw, &entry.Value); err != nil {
			return err
		}
		entries = append(entries, entry)
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	*dst = Map[K, V]{Entries: entries, Valid: true}
	return nil
}

func (src Map[K, V]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, err := src.clickHouseLiteral()
	if err != nil {
		return ""
	}
	return s
}
