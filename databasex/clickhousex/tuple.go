package clickhousex

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// Tuple1 represents a ClickHouse Tuple with 1 element.
// Names optionally carries the column names of a named Tuple.
type Tuple1[T1 any] struct {
	F1    T1
	Names []string
	Valid bool
}

func (dst *Tuple1[T1]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple1[T1]{Names: names}
		return nil
	}
	if len(items) != 1 {
		return fmt.Errorf("%w: Tuple1 expects 1 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple1[T1]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple1[T1]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 1)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple1[T1]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple1[T1]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 1 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1})
}

func (dst *Tuple1[T1]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple1[T1]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 1)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 1 {
			return fmt.Errorf("%w: Tuple1 expects 1 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple1[T1]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple1[T1]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple2 represents a ClickHouse Tuple with 2 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple2[T1, T2 any] struct {
	F1    T1
	F2    T2
	Names []string
	Valid bool
}

func (dst *Tuple2[T1, T2]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple2[T1, T2]{Names: names}
		return nil
	}
	if len(items) != 2 {
		return fmt.Errorf("%w: Tuple2 expects 2 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple2[T1, T2]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple2[T1, T2]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 2)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple2[T1, T2]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple2[T1, T2]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 2 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2})
}

func (dst *Tuple2[T1, T2]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple2[T1, T2]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 2)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 2 {
			return fmt.Errorf("%w: Tuple2 expects 2 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple2[T1, T2]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple2[T1, T2]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple3 represents a ClickHouse Tuple with 3 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple3[T1, T2, T3 any] struct {
	F1    T1
	F2    T2
	F3    T3
	Names []string
	Valid bool
}

func (dst *Tuple3[T1, T2, T3]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple3[T1, T2, T3]{Names: names}
		return nil
	}
	if len(items) != 3 {
		return fmt.Errorf("%w: Tuple3 expects 3 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple3[T1, T2, T3]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple3[T1, T2, T3]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 3)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	{
		s, err := encodeLiteral(src.F3)
		if err != nil {
			return "", err
		}
		parts[2] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple3[T1, T2, T3]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple3[T1, T2, T3]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 3 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 3 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[2])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F3)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2, src.F3})
}

func (dst *Tuple3[T1, T2, T3]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple3[T1, T2, T3]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 3)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 3 {
			return fmt.Errorf("%w: Tuple3 expects 3 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple3[T1, T2, T3]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple3[T1, T2, T3]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple4 represents a ClickHouse Tuple with 4 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple4[T1, T2, T3, T4 any] struct {
	F1    T1
	F2    T2
	F3    T3
	F4    T4
	Names []string
	Valid bool
}

func (dst *Tuple4[T1, T2, T3, T4]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple4[T1, T2, T3, T4]{Names: names}
		return nil
	}
	if len(items) != 4 {
		return fmt.Errorf("%w: Tuple4 expects 4 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple4[T1, T2, T3, T4]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple4[T1, T2, T3, T4]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 4)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	{
		s, err := encodeLiteral(src.F3)
		if err != nil {
			return "", err
		}
		parts[2] = s
	}
	{
		s, err := encodeLiteral(src.F4)
		if err != nil {
			return "", err
		}
		parts[3] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple4[T1, T2, T3, T4]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple4[T1, T2, T3, T4]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 4 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 3 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[2])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F3)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 4 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[3])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F4)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2, src.F3, src.F4})
}

func (dst *Tuple4[T1, T2, T3, T4]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple4[T1, T2, T3, T4]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 4)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 4 {
			return fmt.Errorf("%w: Tuple4 expects 4 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple4[T1, T2, T3, T4]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple4[T1, T2, T3, T4]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple5 represents a ClickHouse Tuple with 5 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple5[T1, T2, T3, T4, T5 any] struct {
	F1    T1
	F2    T2
	F3    T3
	F4    T4
	F5    T5
	Names []string
	Valid bool
}

func (dst *Tuple5[T1, T2, T3, T4, T5]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple5[T1, T2, T3, T4, T5]{Names: names}
		return nil
	}
	if len(items) != 5 {
		return fmt.Errorf("%w: Tuple5 expects 5 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple5[T1, T2, T3, T4, T5]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple5[T1, T2, T3, T4, T5]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 5)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	{
		s, err := encodeLiteral(src.F3)
		if err != nil {
			return "", err
		}
		parts[2] = s
	}
	{
		s, err := encodeLiteral(src.F4)
		if err != nil {
			return "", err
		}
		parts[3] = s
	}
	{
		s, err := encodeLiteral(src.F5)
		if err != nil {
			return "", err
		}
		parts[4] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple5[T1, T2, T3, T4, T5]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple5[T1, T2, T3, T4, T5]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 5 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 3 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[2])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F3)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 4 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[3])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F4)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 5 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[4])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F5)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2, src.F3, src.F4, src.F5})
}

func (dst *Tuple5[T1, T2, T3, T4, T5]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple5[T1, T2, T3, T4, T5]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 5)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 5 {
			return fmt.Errorf("%w: Tuple5 expects 5 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple5[T1, T2, T3, T4, T5]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple5[T1, T2, T3, T4, T5]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple6 represents a ClickHouse Tuple with 6 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple6[T1, T2, T3, T4, T5, T6 any] struct {
	F1    T1
	F2    T2
	F3    T3
	F4    T4
	F5    T5
	F6    T6
	Names []string
	Valid bool
}

func (dst *Tuple6[T1, T2, T3, T4, T5, T6]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple6[T1, T2, T3, T4, T5, T6]{Names: names}
		return nil
	}
	if len(items) != 6 {
		return fmt.Errorf("%w: Tuple6 expects 6 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple6[T1, T2, T3, T4, T5, T6]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple6[T1, T2, T3, T4, T5, T6]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 6)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	{
		s, err := encodeLiteral(src.F3)
		if err != nil {
			return "", err
		}
		parts[2] = s
	}
	{
		s, err := encodeLiteral(src.F4)
		if err != nil {
			return "", err
		}
		parts[3] = s
	}
	{
		s, err := encodeLiteral(src.F5)
		if err != nil {
			return "", err
		}
		parts[4] = s
	}
	{
		s, err := encodeLiteral(src.F6)
		if err != nil {
			return "", err
		}
		parts[5] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple6[T1, T2, T3, T4, T5, T6]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple6[T1, T2, T3, T4, T5, T6]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 6 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 3 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[2])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F3)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 4 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[3])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F4)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 5 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[4])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F5)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 6 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[5])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F6)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2, src.F3, src.F4, src.F5, src.F6})
}

func (dst *Tuple6[T1, T2, T3, T4, T5, T6]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple6[T1, T2, T3, T4, T5, T6]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 6)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 6 {
			return fmt.Errorf("%w: Tuple6 expects 6 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple6[T1, T2, T3, T4, T5, T6]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple6[T1, T2, T3, T4, T5, T6]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple7 represents a ClickHouse Tuple with 7 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple7[T1, T2, T3, T4, T5, T6, T7 any] struct {
	F1    T1
	F2    T2
	F3    T3
	F4    T4
	F5    T5
	F6    T6
	F7    T7
	Names []string
	Valid bool
}

func (dst *Tuple7[T1, T2, T3, T4, T5, T6, T7]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple7[T1, T2, T3, T4, T5, T6, T7]{Names: names}
		return nil
	}
	if len(items) != 7 {
		return fmt.Errorf("%w: Tuple7 expects 7 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple7[T1, T2, T3, T4, T5, T6, T7]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple7[T1, T2, T3, T4, T5, T6, T7]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 7)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	{
		s, err := encodeLiteral(src.F3)
		if err != nil {
			return "", err
		}
		parts[2] = s
	}
	{
		s, err := encodeLiteral(src.F4)
		if err != nil {
			return "", err
		}
		parts[3] = s
	}
	{
		s, err := encodeLiteral(src.F5)
		if err != nil {
			return "", err
		}
		parts[4] = s
	}
	{
		s, err := encodeLiteral(src.F6)
		if err != nil {
			return "", err
		}
		parts[5] = s
	}
	{
		s, err := encodeLiteral(src.F7)
		if err != nil {
			return "", err
		}
		parts[6] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple7[T1, T2, T3, T4, T5, T6, T7]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple7[T1, T2, T3, T4, T5, T6, T7]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 7 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 3 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[2])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F3)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 4 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[3])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F4)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 5 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[4])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F5)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 6 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[5])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F6)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 7 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[6])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F7)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2, src.F3, src.F4, src.F5, src.F6, src.F7})
}

func (dst *Tuple7[T1, T2, T3, T4, T5, T6, T7]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple7[T1, T2, T3, T4, T5, T6, T7]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 7)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 7 {
			return fmt.Errorf("%w: Tuple7 expects 7 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple7[T1, T2, T3, T4, T5, T6, T7]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple7[T1, T2, T3, T4, T5, T6, T7]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple8 represents a ClickHouse Tuple with 8 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple8[T1, T2, T3, T4, T5, T6, T7, T8 any] struct {
	F1    T1
	F2    T2
	F3    T3
	F4    T4
	F5    T5
	F6    T6
	F7    T7
	F8    T8
	Names []string
	Valid bool
}

func (dst *Tuple8[T1, T2, T3, T4, T5, T6, T7, T8]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple8[T1, T2, T3, T4, T5, T6, T7, T8]{Names: names}
		return nil
	}
	if len(items) != 8 {
		return fmt.Errorf("%w: Tuple8 expects 8 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple8[T1, T2, T3, T4, T5, T6, T7, T8]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple8[T1, T2, T3, T4, T5, T6, T7, T8]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 8)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	{
		s, err := encodeLiteral(src.F3)
		if err != nil {
			return "", err
		}
		parts[2] = s
	}
	{
		s, err := encodeLiteral(src.F4)
		if err != nil {
			return "", err
		}
		parts[3] = s
	}
	{
		s, err := encodeLiteral(src.F5)
		if err != nil {
			return "", err
		}
		parts[4] = s
	}
	{
		s, err := encodeLiteral(src.F6)
		if err != nil {
			return "", err
		}
		parts[5] = s
	}
	{
		s, err := encodeLiteral(src.F7)
		if err != nil {
			return "", err
		}
		parts[6] = s
	}
	{
		s, err := encodeLiteral(src.F8)
		if err != nil {
			return "", err
		}
		parts[7] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple8[T1, T2, T3, T4, T5, T6, T7, T8]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple8[T1, T2, T3, T4, T5, T6, T7, T8]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 8 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 3 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[2])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F3)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 4 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[3])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F4)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 5 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[4])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F5)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 6 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[5])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F6)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 7 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[6])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F7)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 8 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[7])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F8)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2, src.F3, src.F4, src.F5, src.F6, src.F7, src.F8})
}

func (dst *Tuple8[T1, T2, T3, T4, T5, T6, T7, T8]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple8[T1, T2, T3, T4, T5, T6, T7, T8]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 8)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 8 {
			return fmt.Errorf("%w: Tuple8 expects 8 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple8[T1, T2, T3, T4, T5, T6, T7, T8]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple8[T1, T2, T3, T4, T5, T6, T7, T8]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple9 represents a ClickHouse Tuple with 9 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple9[T1, T2, T3, T4, T5, T6, T7, T8, T9 any] struct {
	F1    T1
	F2    T2
	F3    T3
	F4    T4
	F5    T5
	F6    T6
	F7    T7
	F8    T8
	F9    T9
	Names []string
	Valid bool
}

func (dst *Tuple9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{Names: names}
		return nil
	}
	if len(items) != 9 {
		return fmt.Errorf("%w: Tuple9 expects 9 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple9[T1, T2, T3, T4, T5, T6, T7, T8, T9]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 9)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	{
		s, err := encodeLiteral(src.F3)
		if err != nil {
			return "", err
		}
		parts[2] = s
	}
	{
		s, err := encodeLiteral(src.F4)
		if err != nil {
			return "", err
		}
		parts[3] = s
	}
	{
		s, err := encodeLiteral(src.F5)
		if err != nil {
			return "", err
		}
		parts[4] = s
	}
	{
		s, err := encodeLiteral(src.F6)
		if err != nil {
			return "", err
		}
		parts[5] = s
	}
	{
		s, err := encodeLiteral(src.F7)
		if err != nil {
			return "", err
		}
		parts[6] = s
	}
	{
		s, err := encodeLiteral(src.F8)
		if err != nil {
			return "", err
		}
		parts[7] = s
	}
	{
		s, err := encodeLiteral(src.F9)
		if err != nil {
			return "", err
		}
		parts[8] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 9 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 3 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[2])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F3)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 4 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[3])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F4)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 5 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[4])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F5)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 6 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[5])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F6)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 7 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[6])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F7)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 8 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[7])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F8)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 9 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[8])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F9)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2, src.F3, src.F4, src.F5, src.F6, src.F7, src.F8, src.F9})
}

func (dst *Tuple9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple9[T1, T2, T3, T4, T5, T6, T7, T8, T9]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 9)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 9 {
			return fmt.Errorf("%w: Tuple9 expects 9 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple9[T1, T2, T3, T4, T5, T6, T7, T8, T9]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple9[T1, T2, T3, T4, T5, T6, T7, T8, T9]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple10 represents a ClickHouse Tuple with 10 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10 any] struct {
	F1    T1
	F2    T2
	F3    T3
	F4    T4
	F5    T5
	F6    T6
	F7    T7
	F8    T8
	F9    T9
	F10   T10
	Names []string
	Valid bool
}

func (dst *Tuple10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{Names: names}
		return nil
	}
	if len(items) != 10 {
		return fmt.Errorf("%w: Tuple10 expects 10 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[9], &out.F10); err != nil {
		return fmt.Errorf("%w: field 10: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 10)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	{
		s, err := encodeLiteral(src.F3)
		if err != nil {
			return "", err
		}
		parts[2] = s
	}
	{
		s, err := encodeLiteral(src.F4)
		if err != nil {
			return "", err
		}
		parts[3] = s
	}
	{
		s, err := encodeLiteral(src.F5)
		if err != nil {
			return "", err
		}
		parts[4] = s
	}
	{
		s, err := encodeLiteral(src.F6)
		if err != nil {
			return "", err
		}
		parts[5] = s
	}
	{
		s, err := encodeLiteral(src.F7)
		if err != nil {
			return "", err
		}
		parts[6] = s
	}
	{
		s, err := encodeLiteral(src.F8)
		if err != nil {
			return "", err
		}
		parts[7] = s
	}
	{
		s, err := encodeLiteral(src.F9)
		if err != nil {
			return "", err
		}
		parts[8] = s
	}
	{
		s, err := encodeLiteral(src.F10)
		if err != nil {
			return "", err
		}
		parts[9] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 10 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 3 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[2])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F3)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 4 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[3])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F4)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 5 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[4])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F5)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 6 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[5])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F6)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 7 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[6])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F7)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 8 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[7])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F8)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 9 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[8])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F9)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 10 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[9])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F10)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2, src.F3, src.F4, src.F5, src.F6, src.F7, src.F8, src.F9, src.F10})
}

func (dst *Tuple10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 10)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 10 {
			return fmt.Errorf("%w: Tuple10 expects 10 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[9], &out.F10); err != nil {
		return fmt.Errorf("%w: field 10: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple10[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple11 represents a ClickHouse Tuple with 11 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11 any] struct {
	F1    T1
	F2    T2
	F3    T3
	F4    T4
	F5    T5
	F6    T6
	F7    T7
	F8    T8
	F9    T9
	F10   T10
	F11   T11
	Names []string
	Valid bool
}

func (dst *Tuple11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{Names: names}
		return nil
	}
	if len(items) != 11 {
		return fmt.Errorf("%w: Tuple11 expects 11 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[9], &out.F10); err != nil {
		return fmt.Errorf("%w: field 10: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[10], &out.F11); err != nil {
		return fmt.Errorf("%w: field 11: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 11)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	{
		s, err := encodeLiteral(src.F3)
		if err != nil {
			return "", err
		}
		parts[2] = s
	}
	{
		s, err := encodeLiteral(src.F4)
		if err != nil {
			return "", err
		}
		parts[3] = s
	}
	{
		s, err := encodeLiteral(src.F5)
		if err != nil {
			return "", err
		}
		parts[4] = s
	}
	{
		s, err := encodeLiteral(src.F6)
		if err != nil {
			return "", err
		}
		parts[5] = s
	}
	{
		s, err := encodeLiteral(src.F7)
		if err != nil {
			return "", err
		}
		parts[6] = s
	}
	{
		s, err := encodeLiteral(src.F8)
		if err != nil {
			return "", err
		}
		parts[7] = s
	}
	{
		s, err := encodeLiteral(src.F9)
		if err != nil {
			return "", err
		}
		parts[8] = s
	}
	{
		s, err := encodeLiteral(src.F10)
		if err != nil {
			return "", err
		}
		parts[9] = s
	}
	{
		s, err := encodeLiteral(src.F11)
		if err != nil {
			return "", err
		}
		parts[10] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 11 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 3 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[2])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F3)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 4 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[3])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F4)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 5 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[4])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F5)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 6 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[5])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F6)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 7 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[6])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F7)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 8 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[7])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F8)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 9 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[8])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F9)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 10 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[9])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F10)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 11 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[10])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F11)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2, src.F3, src.F4, src.F5, src.F6, src.F7, src.F8, src.F9, src.F10, src.F11})
}

func (dst *Tuple11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 11)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 11 {
			return fmt.Errorf("%w: Tuple11 expects 11 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[9], &out.F10); err != nil {
		return fmt.Errorf("%w: field 10: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[10], &out.F11); err != nil {
		return fmt.Errorf("%w: field 11: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple11[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple12 represents a ClickHouse Tuple with 12 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12 any] struct {
	F1    T1
	F2    T2
	F3    T3
	F4    T4
	F5    T5
	F6    T6
	F7    T7
	F8    T8
	F9    T9
	F10   T10
	F11   T11
	F12   T12
	Names []string
	Valid bool
}

func (dst *Tuple12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{Names: names}
		return nil
	}
	if len(items) != 12 {
		return fmt.Errorf("%w: Tuple12 expects 12 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[9], &out.F10); err != nil {
		return fmt.Errorf("%w: field 10: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[10], &out.F11); err != nil {
		return fmt.Errorf("%w: field 11: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[11], &out.F12); err != nil {
		return fmt.Errorf("%w: field 12: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 12)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	{
		s, err := encodeLiteral(src.F3)
		if err != nil {
			return "", err
		}
		parts[2] = s
	}
	{
		s, err := encodeLiteral(src.F4)
		if err != nil {
			return "", err
		}
		parts[3] = s
	}
	{
		s, err := encodeLiteral(src.F5)
		if err != nil {
			return "", err
		}
		parts[4] = s
	}
	{
		s, err := encodeLiteral(src.F6)
		if err != nil {
			return "", err
		}
		parts[5] = s
	}
	{
		s, err := encodeLiteral(src.F7)
		if err != nil {
			return "", err
		}
		parts[6] = s
	}
	{
		s, err := encodeLiteral(src.F8)
		if err != nil {
			return "", err
		}
		parts[7] = s
	}
	{
		s, err := encodeLiteral(src.F9)
		if err != nil {
			return "", err
		}
		parts[8] = s
	}
	{
		s, err := encodeLiteral(src.F10)
		if err != nil {
			return "", err
		}
		parts[9] = s
	}
	{
		s, err := encodeLiteral(src.F11)
		if err != nil {
			return "", err
		}
		parts[10] = s
	}
	{
		s, err := encodeLiteral(src.F12)
		if err != nil {
			return "", err
		}
		parts[11] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 12 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 3 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[2])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F3)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 4 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[3])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F4)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 5 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[4])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F5)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 6 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[5])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F6)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 7 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[6])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F7)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 8 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[7])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F8)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 9 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[8])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F9)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 10 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[9])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F10)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 11 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[10])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F11)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 12 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[11])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F12)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2, src.F3, src.F4, src.F5, src.F6, src.F7, src.F8, src.F9, src.F10, src.F11, src.F12})
}

func (dst *Tuple12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 12)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 12 {
			return fmt.Errorf("%w: Tuple12 expects 12 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[9], &out.F10); err != nil {
		return fmt.Errorf("%w: field 10: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[10], &out.F11); err != nil {
		return fmt.Errorf("%w: field 11: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[11], &out.F12); err != nil {
		return fmt.Errorf("%w: field 12: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple12[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple13 represents a ClickHouse Tuple with 13 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13 any] struct {
	F1    T1
	F2    T2
	F3    T3
	F4    T4
	F5    T5
	F6    T6
	F7    T7
	F8    T8
	F9    T9
	F10   T10
	F11   T11
	F12   T12
	F13   T13
	Names []string
	Valid bool
}

func (dst *Tuple13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{Names: names}
		return nil
	}
	if len(items) != 13 {
		return fmt.Errorf("%w: Tuple13 expects 13 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[9], &out.F10); err != nil {
		return fmt.Errorf("%w: field 10: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[10], &out.F11); err != nil {
		return fmt.Errorf("%w: field 11: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[11], &out.F12); err != nil {
		return fmt.Errorf("%w: field 12: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[12], &out.F13); err != nil {
		return fmt.Errorf("%w: field 13: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 13)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	{
		s, err := encodeLiteral(src.F3)
		if err != nil {
			return "", err
		}
		parts[2] = s
	}
	{
		s, err := encodeLiteral(src.F4)
		if err != nil {
			return "", err
		}
		parts[3] = s
	}
	{
		s, err := encodeLiteral(src.F5)
		if err != nil {
			return "", err
		}
		parts[4] = s
	}
	{
		s, err := encodeLiteral(src.F6)
		if err != nil {
			return "", err
		}
		parts[5] = s
	}
	{
		s, err := encodeLiteral(src.F7)
		if err != nil {
			return "", err
		}
		parts[6] = s
	}
	{
		s, err := encodeLiteral(src.F8)
		if err != nil {
			return "", err
		}
		parts[7] = s
	}
	{
		s, err := encodeLiteral(src.F9)
		if err != nil {
			return "", err
		}
		parts[8] = s
	}
	{
		s, err := encodeLiteral(src.F10)
		if err != nil {
			return "", err
		}
		parts[9] = s
	}
	{
		s, err := encodeLiteral(src.F11)
		if err != nil {
			return "", err
		}
		parts[10] = s
	}
	{
		s, err := encodeLiteral(src.F12)
		if err != nil {
			return "", err
		}
		parts[11] = s
	}
	{
		s, err := encodeLiteral(src.F13)
		if err != nil {
			return "", err
		}
		parts[12] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 13 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 3 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[2])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F3)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 4 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[3])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F4)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 5 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[4])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F5)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 6 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[5])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F6)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 7 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[6])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F7)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 8 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[7])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F8)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 9 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[8])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F9)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 10 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[9])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F10)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 11 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[10])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F11)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 12 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[11])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F12)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 13 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[12])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F13)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2, src.F3, src.F4, src.F5, src.F6, src.F7, src.F8, src.F9, src.F10, src.F11, src.F12, src.F13})
}

func (dst *Tuple13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 13)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 13 {
			return fmt.Errorf("%w: Tuple13 expects 13 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[9], &out.F10); err != nil {
		return fmt.Errorf("%w: field 10: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[10], &out.F11); err != nil {
		return fmt.Errorf("%w: field 11: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[11], &out.F12); err != nil {
		return fmt.Errorf("%w: field 12: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[12], &out.F13); err != nil {
		return fmt.Errorf("%w: field 13: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple13[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple14 represents a ClickHouse Tuple with 14 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14 any] struct {
	F1    T1
	F2    T2
	F3    T3
	F4    T4
	F5    T5
	F6    T6
	F7    T7
	F8    T8
	F9    T9
	F10   T10
	F11   T11
	F12   T12
	F13   T13
	F14   T14
	Names []string
	Valid bool
}

func (dst *Tuple14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{Names: names}
		return nil
	}
	if len(items) != 14 {
		return fmt.Errorf("%w: Tuple14 expects 14 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[9], &out.F10); err != nil {
		return fmt.Errorf("%w: field 10: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[10], &out.F11); err != nil {
		return fmt.Errorf("%w: field 11: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[11], &out.F12); err != nil {
		return fmt.Errorf("%w: field 12: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[12], &out.F13); err != nil {
		return fmt.Errorf("%w: field 13: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[13], &out.F14); err != nil {
		return fmt.Errorf("%w: field 14: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 14)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	{
		s, err := encodeLiteral(src.F3)
		if err != nil {
			return "", err
		}
		parts[2] = s
	}
	{
		s, err := encodeLiteral(src.F4)
		if err != nil {
			return "", err
		}
		parts[3] = s
	}
	{
		s, err := encodeLiteral(src.F5)
		if err != nil {
			return "", err
		}
		parts[4] = s
	}
	{
		s, err := encodeLiteral(src.F6)
		if err != nil {
			return "", err
		}
		parts[5] = s
	}
	{
		s, err := encodeLiteral(src.F7)
		if err != nil {
			return "", err
		}
		parts[6] = s
	}
	{
		s, err := encodeLiteral(src.F8)
		if err != nil {
			return "", err
		}
		parts[7] = s
	}
	{
		s, err := encodeLiteral(src.F9)
		if err != nil {
			return "", err
		}
		parts[8] = s
	}
	{
		s, err := encodeLiteral(src.F10)
		if err != nil {
			return "", err
		}
		parts[9] = s
	}
	{
		s, err := encodeLiteral(src.F11)
		if err != nil {
			return "", err
		}
		parts[10] = s
	}
	{
		s, err := encodeLiteral(src.F12)
		if err != nil {
			return "", err
		}
		parts[11] = s
	}
	{
		s, err := encodeLiteral(src.F13)
		if err != nil {
			return "", err
		}
		parts[12] = s
	}
	{
		s, err := encodeLiteral(src.F14)
		if err != nil {
			return "", err
		}
		parts[13] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 14 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 3 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[2])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F3)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 4 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[3])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F4)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 5 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[4])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F5)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 6 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[5])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F6)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 7 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[6])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F7)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 8 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[7])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F8)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 9 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[8])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F9)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 10 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[9])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F10)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 11 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[10])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F11)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 12 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[11])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F12)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 13 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[12])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F13)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 14 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[13])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F14)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2, src.F3, src.F4, src.F5, src.F6, src.F7, src.F8, src.F9, src.F10, src.F11, src.F12, src.F13, src.F14})
}

func (dst *Tuple14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 14)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 14 {
			return fmt.Errorf("%w: Tuple14 expects 14 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[9], &out.F10); err != nil {
		return fmt.Errorf("%w: field 10: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[10], &out.F11); err != nil {
		return fmt.Errorf("%w: field 11: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[11], &out.F12); err != nil {
		return fmt.Errorf("%w: field 12: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[12], &out.F13); err != nil {
		return fmt.Errorf("%w: field 13: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[13], &out.F14); err != nil {
		return fmt.Errorf("%w: field 14: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple14[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple15 represents a ClickHouse Tuple with 15 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15 any] struct {
	F1    T1
	F2    T2
	F3    T3
	F4    T4
	F5    T5
	F6    T6
	F7    T7
	F8    T8
	F9    T9
	F10   T10
	F11   T11
	F12   T12
	F13   T13
	F14   T14
	F15   T15
	Names []string
	Valid bool
}

func (dst *Tuple15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{Names: names}
		return nil
	}
	if len(items) != 15 {
		return fmt.Errorf("%w: Tuple15 expects 15 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[9], &out.F10); err != nil {
		return fmt.Errorf("%w: field 10: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[10], &out.F11); err != nil {
		return fmt.Errorf("%w: field 11: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[11], &out.F12); err != nil {
		return fmt.Errorf("%w: field 12: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[12], &out.F13); err != nil {
		return fmt.Errorf("%w: field 13: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[13], &out.F14); err != nil {
		return fmt.Errorf("%w: field 14: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[14], &out.F15); err != nil {
		return fmt.Errorf("%w: field 15: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 15)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	{
		s, err := encodeLiteral(src.F3)
		if err != nil {
			return "", err
		}
		parts[2] = s
	}
	{
		s, err := encodeLiteral(src.F4)
		if err != nil {
			return "", err
		}
		parts[3] = s
	}
	{
		s, err := encodeLiteral(src.F5)
		if err != nil {
			return "", err
		}
		parts[4] = s
	}
	{
		s, err := encodeLiteral(src.F6)
		if err != nil {
			return "", err
		}
		parts[5] = s
	}
	{
		s, err := encodeLiteral(src.F7)
		if err != nil {
			return "", err
		}
		parts[6] = s
	}
	{
		s, err := encodeLiteral(src.F8)
		if err != nil {
			return "", err
		}
		parts[7] = s
	}
	{
		s, err := encodeLiteral(src.F9)
		if err != nil {
			return "", err
		}
		parts[8] = s
	}
	{
		s, err := encodeLiteral(src.F10)
		if err != nil {
			return "", err
		}
		parts[9] = s
	}
	{
		s, err := encodeLiteral(src.F11)
		if err != nil {
			return "", err
		}
		parts[10] = s
	}
	{
		s, err := encodeLiteral(src.F12)
		if err != nil {
			return "", err
		}
		parts[11] = s
	}
	{
		s, err := encodeLiteral(src.F13)
		if err != nil {
			return "", err
		}
		parts[12] = s
	}
	{
		s, err := encodeLiteral(src.F14)
		if err != nil {
			return "", err
		}
		parts[13] = s
	}
	{
		s, err := encodeLiteral(src.F15)
		if err != nil {
			return "", err
		}
		parts[14] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 15 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 3 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[2])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F3)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 4 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[3])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F4)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 5 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[4])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F5)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 6 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[5])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F6)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 7 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[6])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F7)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 8 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[7])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F8)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 9 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[8])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F9)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 10 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[9])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F10)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 11 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[10])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F11)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 12 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[11])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F12)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 13 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[12])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F13)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 14 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[13])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F14)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 15 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[14])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F15)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2, src.F3, src.F4, src.F5, src.F6, src.F7, src.F8, src.F9, src.F10, src.F11, src.F12, src.F13, src.F14, src.F15})
}

func (dst *Tuple15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 15)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 15 {
			return fmt.Errorf("%w: Tuple15 expects 15 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[9], &out.F10); err != nil {
		return fmt.Errorf("%w: field 10: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[10], &out.F11); err != nil {
		return fmt.Errorf("%w: field 11: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[11], &out.F12); err != nil {
		return fmt.Errorf("%w: field 12: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[12], &out.F13); err != nil {
		return fmt.Errorf("%w: field 13: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[13], &out.F14); err != nil {
		return fmt.Errorf("%w: field 14: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[14], &out.F15); err != nil {
		return fmt.Errorf("%w: field 15: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple15[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

// Tuple16 represents a ClickHouse Tuple with 16 elements.
// Names optionally carries the column names of a named Tuple.
type Tuple16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16 any] struct {
	F1    T1
	F2    T2
	F3    T3
	F4    T4
	F5    T5
	F6    T6
	F7    T7
	F8    T8
	F9    T9
	F10   T10
	F11   T11
	F12   T12
	F13   T13
	F14   T14
	F15   T15
	F16   T16
	Names []string
	Valid bool
}

func (dst *Tuple16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]) Scan(src any) error {
	names := dst.Names
	items, isNull, err := parseTupleSource(src, names)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Tuple16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{Names: names}
		return nil
	}
	if len(items) != 16 {
		return fmt.Errorf("%w: Tuple16 expects 16 elements, got %d", ErrInvalidComposite, len(items))
	}
	var out Tuple16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]
	out.Names = names
	if err := decodeInto(items[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[9], &out.F10); err != nil {
		return fmt.Errorf("%w: field 10: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[10], &out.F11); err != nil {
		return fmt.Errorf("%w: field 11: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[11], &out.F12); err != nil {
		return fmt.Errorf("%w: field 12: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[12], &out.F13); err != nil {
		return fmt.Errorf("%w: field 13: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[13], &out.F14); err != nil {
		return fmt.Errorf("%w: field 14: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[14], &out.F15); err != nil {
		return fmt.Errorf("%w: field 15: %v", ErrInvalidComposite, err)
	}
	if err := decodeInto(items[15], &out.F16); err != nil {
		return fmt.Errorf("%w: field 16: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	parts := make([]string, 16)
	{
		s, err := encodeLiteral(src.F1)
		if err != nil {
			return "", err
		}
		parts[0] = s
	}
	{
		s, err := encodeLiteral(src.F2)
		if err != nil {
			return "", err
		}
		parts[1] = s
	}
	{
		s, err := encodeLiteral(src.F3)
		if err != nil {
			return "", err
		}
		parts[2] = s
	}
	{
		s, err := encodeLiteral(src.F4)
		if err != nil {
			return "", err
		}
		parts[3] = s
	}
	{
		s, err := encodeLiteral(src.F5)
		if err != nil {
			return "", err
		}
		parts[4] = s
	}
	{
		s, err := encodeLiteral(src.F6)
		if err != nil {
			return "", err
		}
		parts[5] = s
	}
	{
		s, err := encodeLiteral(src.F7)
		if err != nil {
			return "", err
		}
		parts[6] = s
	}
	{
		s, err := encodeLiteral(src.F8)
		if err != nil {
			return "", err
		}
		parts[7] = s
	}
	{
		s, err := encodeLiteral(src.F9)
		if err != nil {
			return "", err
		}
		parts[8] = s
	}
	{
		s, err := encodeLiteral(src.F10)
		if err != nil {
			return "", err
		}
		parts[9] = s
	}
	{
		s, err := encodeLiteral(src.F11)
		if err != nil {
			return "", err
		}
		parts[10] = s
	}
	{
		s, err := encodeLiteral(src.F12)
		if err != nil {
			return "", err
		}
		parts[11] = s
	}
	{
		s, err := encodeLiteral(src.F13)
		if err != nil {
			return "", err
		}
		parts[12] = s
	}
	{
		s, err := encodeLiteral(src.F14)
		if err != nil {
			return "", err
		}
		parts[13] = s
	}
	{
		s, err := encodeLiteral(src.F15)
		if err != nil {
			return "", err
		}
		parts[14] = s
	}
	{
		s, err := encodeLiteral(src.F16)
		if err != nil {
			return "", err
		}
		parts[15] = s
	}
	return "(" + strings.Join(parts, ",") + ")", nil
}

func (src Tuple16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Tuple16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if len(src.Names) == 16 && allNamesSet(src.Names) {
		var b strings.Builder
		b.WriteByte('{')
		{
			if 1 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[0])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F1)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 2 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[1])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F2)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 3 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[2])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F3)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 4 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[3])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F4)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 5 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[4])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F5)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 6 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[5])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F6)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 7 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[6])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F7)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 8 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[7])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F8)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 9 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[8])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F9)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 10 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[9])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F10)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 11 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[10])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F11)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 12 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[11])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F12)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 13 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[12])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F13)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 14 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[13])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F14)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 15 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[14])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F15)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		{
			if 16 > 1 {
				b.WriteByte(',')
			}
			nb, err := json.Marshal(src.Names[15])
			if err != nil {
				return nil, err
			}
			vb, err := json.Marshal(src.F16)
			if err != nil {
				return nil, err
			}
			b.Write(nb)
			b.WriteByte(':')
			b.Write(vb)
		}
		b.WriteByte('}')
		return []byte(b.String()), nil
	}
	return json.Marshal([]any{src.F1, src.F2, src.F3, src.F4, src.F5, src.F6, src.F7, src.F8, src.F9, src.F10, src.F11, src.F12, src.F13, src.F14, src.F15, src.F16})
}

func (dst *Tuple16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Tuple16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]{}
		return nil
	}
	names := dst.Names
	trimmed := bytes.TrimSpace(data)
	var raws []json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var err error
		raws, err = tupleObjectValues(trimmed, names, 16)
		if err != nil {
			return err
		}
	} else {
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return err
		}
		if len(raws) != 16 {
			return fmt.Errorf("%w: Tuple16 expects 16 elements, got %d", ErrInvalidComposite, len(raws))
		}
	}
	var out Tuple16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]
	out.Names = names
	if err := decodeJSONInto(raws[0], &out.F1); err != nil {
		return fmt.Errorf("%w: field 1: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[1], &out.F2); err != nil {
		return fmt.Errorf("%w: field 2: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[2], &out.F3); err != nil {
		return fmt.Errorf("%w: field 3: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[3], &out.F4); err != nil {
		return fmt.Errorf("%w: field 4: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[4], &out.F5); err != nil {
		return fmt.Errorf("%w: field 5: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[5], &out.F6); err != nil {
		return fmt.Errorf("%w: field 6: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[6], &out.F7); err != nil {
		return fmt.Errorf("%w: field 7: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[7], &out.F8); err != nil {
		return fmt.Errorf("%w: field 8: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[8], &out.F9); err != nil {
		return fmt.Errorf("%w: field 9: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[9], &out.F10); err != nil {
		return fmt.Errorf("%w: field 10: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[10], &out.F11); err != nil {
		return fmt.Errorf("%w: field 11: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[11], &out.F12); err != nil {
		return fmt.Errorf("%w: field 12: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[12], &out.F13); err != nil {
		return fmt.Errorf("%w: field 13: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[13], &out.F14); err != nil {
		return fmt.Errorf("%w: field 14: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[14], &out.F15); err != nil {
		return fmt.Errorf("%w: field 15: %v", ErrInvalidComposite, err)
	}
	if err := decodeJSONInto(raws[15], &out.F16); err != nil {
		return fmt.Errorf("%w: field 16: %v", ErrInvalidComposite, err)
	}
	out.Valid = true
	*dst = out
	return nil
}

func (src Tuple16[T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16]) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}
