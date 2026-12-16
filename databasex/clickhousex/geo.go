package clickhousex

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Point represents a ClickHouse Point value, stored as Tuple(Float64, Float64).
type Point struct {
	X     float64
	Y     float64
	Valid bool
}

// parsePointSource parses a point from a tuple, array or object source.
func parsePointSource(src any) (x, y float64, isNull bool, err error) {
	if src == nil {
		return 0, 0, true, nil
	}
	if p, ok := src.(Point); ok {
		if !p.Valid {
			return 0, 0, true, nil
		}
		return p.X, p.Y, false, nil
	}
	items, isNull, err := parseListSource(src)
	if err != nil {
		return 0, 0, false, err
	}
	if isNull {
		return 0, 0, true, nil
	}
	if len(items) != 2 {
		return 0, 0, false, fmt.Errorf("%w: Point requires 2 coordinates", ErrInvalidComposite)
	}
	if err := decodeInto(items[0], &x); err != nil {
		return 0, 0, false, err
	}
	if err := decodeInto(items[1], &y); err != nil {
		return 0, 0, false, err
	}
	return x, y, false, nil
}

func (dst *Point) Scan(src any) error {
	x, y, isNull, err := parsePointSource(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Point{}
		return nil
	}
	*dst = Point{X: x, Y: y, Valid: true}
	return nil
}

func (src Point) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return "(" + strconv.FormatFloat(src.X, 'g', -1, 64) + "," + strconv.FormatFloat(src.Y, 'g', -1, 64) + ")", nil
}

func (src Point) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return src.clickHouseLiteral()
}

func (src Point) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	}{X: src.X, Y: src.Y})
}

func (dst *Point) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Point{}
		return nil
	}
	raw := strings.TrimSpace(string(data))
	if len(raw) > 0 && raw[0] == '[' {
		var a [2]float64
		if err := json.Unmarshal(data, &a); err != nil {
			return err
		}
		*dst = Point{X: a[0], Y: a[1], Valid: true}
		return nil
	}
	var obj struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return err
	}
	*dst = Point{X: obj.X, Y: obj.Y, Valid: true}
	return nil
}

func (src Point) keyString() string {
	if !src.Valid {
		return "null"
	}
	s, _ := src.clickHouseLiteral()
	return s
}

func scanPoints(src any) ([]Point, bool, error) {
	items, isNull, err := parseListSource(src)
	if err != nil {
		return nil, false, err
	}
	if isNull {
		return nil, true, nil
	}
	points := make([]Point, len(items))
	for i, item := range items {
		if err := decodeInto(item, &points[i]); err != nil {
			return nil, false, fmt.Errorf("%w: point %d: %v", ErrInvalidComposite, i, err)
		}
	}
	return points, false, nil
}

func pointsLiteral(points []Point) (string, error) {
	parts := make([]string, len(points))
	for i, p := range points {
		s, err := encodeLiteral(p)
		if err != nil {
			return "", err
		}
		parts[i] = s
	}
	return "[" + strings.Join(parts, ",") + "]", nil
}

func marshalPointsJSON(points []Point) ([]byte, error) {
	if points == nil {
		points = make([]Point, 0)
	}
	return json.Marshal(points)
}

func unmarshalPointsJSON(data []byte) ([]Point, error) {
	var raws []json.RawMessage
	if err := json.Unmarshal(data, &raws); err != nil {
		return nil, err
	}
	points := make([]Point, len(raws))
	for i, raw := range raws {
		if err := json.Unmarshal(raw, &points[i]); err != nil {
			return nil, err
		}
	}
	return points, nil
}

// Ring represents a ClickHouse Ring value, Array(Point).
type Ring struct {
	Points []Point
	Valid  bool
}

func (dst *Ring) Scan(src any) error {
	pts, isNull, err := scanPoints(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Ring{}
		return nil
	}
	*dst = Ring{Points: pts, Valid: true}
	return nil
}
func (src Ring) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return pointsLiteral(src.Points)
}
func (src Ring) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return pointsLiteral(src.Points)
}
func (src Ring) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return marshalPointsJSON(src.Points)
}
func (dst *Ring) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Ring{}
		return nil
	}
	pts, err := unmarshalPointsJSON(data)
	if err != nil {
		return err
	}
	*dst = Ring{Points: pts, Valid: true}
	return nil
}

// LineString represents a ClickHouse LineString value, Array(Point).
type LineString struct {
	Points []Point
	Valid  bool
}

func (dst *LineString) Scan(src any) error {
	pts, isNull, err := scanPoints(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = LineString{}
		return nil
	}
	*dst = LineString{Points: pts, Valid: true}
	return nil
}
func (src LineString) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return pointsLiteral(src.Points)
}
func (src LineString) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return pointsLiteral(src.Points)
}
func (src LineString) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return marshalPointsJSON(src.Points)
}
func (dst *LineString) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = LineString{}
		return nil
	}
	pts, err := unmarshalPointsJSON(data)
	if err != nil {
		return err
	}
	*dst = LineString{Points: pts, Valid: true}
	return nil
}

// MultiPoint represents a ClickHouse MultiPoint value, Array(Point).
type MultiPoint struct {
	Points []Point
	Valid  bool
}

func (dst *MultiPoint) Scan(src any) error {
	pts, isNull, err := scanPoints(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = MultiPoint{}
		return nil
	}
	*dst = MultiPoint{Points: pts, Valid: true}
	return nil
}
func (src MultiPoint) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return pointsLiteral(src.Points)
}
func (src MultiPoint) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return pointsLiteral(src.Points)
}
func (src MultiPoint) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return marshalPointsJSON(src.Points)
}
func (dst *MultiPoint) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = MultiPoint{}
		return nil
	}
	pts, err := unmarshalPointsJSON(data)
	if err != nil {
		return err
	}
	*dst = MultiPoint{Points: pts, Valid: true}
	return nil
}

func scanRings(src any) ([][]Point, bool, error) {
	items, isNull, err := parseListSource(src)
	if err != nil {
		return nil, false, err
	}
	if isNull {
		return nil, true, nil
	}
	rings := make([][]Point, len(items))
	for i, item := range items {
		pts, isNull, err := scanPoints(item)
		if err != nil {
			return nil, false, err
		}
		if isNull {
			return nil, false, fmt.Errorf("%w: null ring", ErrInvalidComposite)
		}
		rings[i] = pts
	}
	return rings, false, nil
}

func ringsLiteral(rings [][]Point) (string, error) {
	parts := make([]string, len(rings))
	for i, ring := range rings {
		s, err := pointsLiteral(ring)
		if err != nil {
			return "", err
		}
		parts[i] = s
	}
	return "[" + strings.Join(parts, ",") + "]", nil
}

func marshalRingsJSON(rings [][]Point) ([]byte, error) {
	if rings == nil {
		rings = make([][]Point, 0)
	}
	return json.Marshal(rings)
}

func unmarshalRingsJSON(data []byte) ([][]Point, error) {
	var raws []json.RawMessage
	if err := json.Unmarshal(data, &raws); err != nil {
		return nil, err
	}
	rings := make([][]Point, len(raws))
	for i, raw := range raws {
		pts, err := unmarshalPointsJSON(raw)
		if err != nil {
			return nil, err
		}
		rings[i] = pts
	}
	return rings, nil
}

// Polygon represents a ClickHouse Polygon value, Array(Ring).
type Polygon struct {
	Rings [][]Point
	Valid bool
}

func (dst *Polygon) Scan(src any) error {
	rings, isNull, err := scanRings(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = Polygon{}
		return nil
	}
	*dst = Polygon{Rings: rings, Valid: true}
	return nil
}
func (src Polygon) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return ringsLiteral(src.Rings)
}
func (src Polygon) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return ringsLiteral(src.Rings)
}
func (src Polygon) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return marshalRingsJSON(src.Rings)
}
func (dst *Polygon) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = Polygon{}
		return nil
	}
	rings, err := unmarshalRingsJSON(data)
	if err != nil {
		return err
	}
	*dst = Polygon{Rings: rings, Valid: true}
	return nil
}

// MultiLineString represents a ClickHouse MultiLineString value,
// Array(LineString).
type MultiLineString struct {
	Lines [][]Point
	Valid bool
}

func (dst *MultiLineString) Scan(src any) error {
	lines, isNull, err := scanRings(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = MultiLineString{}
		return nil
	}
	*dst = MultiLineString{Lines: lines, Valid: true}
	return nil
}
func (src MultiLineString) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return ringsLiteral(src.Lines)
}
func (src MultiLineString) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return ringsLiteral(src.Lines)
}
func (src MultiLineString) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	return marshalRingsJSON(src.Lines)
}
func (dst *MultiLineString) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = MultiLineString{}
		return nil
	}
	lines, err := unmarshalRingsJSON(data)
	if err != nil {
		return err
	}
	*dst = MultiLineString{Lines: lines, Valid: true}
	return nil
}

// MultiPolygon represents a ClickHouse MultiPolygon value, Array(Polygon).
type MultiPolygon struct {
	Polygons [][][]Point
	Valid    bool
}

func scanPolygons(src any) ([][][]Point, bool, error) {
	items, isNull, err := parseListSource(src)
	if err != nil {
		return nil, false, err
	}
	if isNull {
		return nil, true, nil
	}
	polygons := make([][][]Point, len(items))
	for i, item := range items {
		rings, isNull, err := scanRings(item)
		if err != nil {
			return nil, false, err
		}
		if isNull {
			return nil, false, fmt.Errorf("%w: null polygon", ErrInvalidComposite)
		}
		polygons[i] = rings
	}
	return polygons, false, nil
}

func polygonsLiteral(polygons [][][]Point) (string, error) {
	parts := make([]string, len(polygons))
	for i, poly := range polygons {
		s, err := ringsLiteral(poly)
		if err != nil {
			return "", err
		}
		parts[i] = s
	}
	return "[" + strings.Join(parts, ",") + "]", nil
}

func (dst *MultiPolygon) Scan(src any) error {
	polys, isNull, err := scanPolygons(src)
	if err != nil {
		return err
	}
	if isNull {
		*dst = MultiPolygon{}
		return nil
	}
	*dst = MultiPolygon{Polygons: polys, Valid: true}
	return nil
}
func (src MultiPolygon) Value() (driver.Value, error) {
	if !src.Valid {
		return nil, nil
	}
	return polygonsLiteral(src.Polygons)
}
func (src MultiPolygon) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return polygonsLiteral(src.Polygons)
}
func (src MultiPolygon) MarshalJSON() ([]byte, error) {
	if !src.Valid {
		return []byte("null"), nil
	}
	if src.Polygons == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(src.Polygons)
}
func (dst *MultiPolygon) UnmarshalJSON(data []byte) error {
	if isJSONNull(data) {
		*dst = MultiPolygon{}
		return nil
	}
	var raws []json.RawMessage
	if err := json.Unmarshal(data, &raws); err != nil {
		return err
	}
	polys := make([][][]Point, len(raws))
	for i, raw := range raws {
		rings, err := unmarshalRingsJSON(raw)
		if err != nil {
			return err
		}
		polys[i] = rings
	}
	*dst = MultiPolygon{Polygons: polys, Valid: true}
	return nil
}

// Geometry represents a ClickHouse Geometry value, a Variant of the geometric
// types.
type Geometry = Variant7[Point, MultiPoint, Ring, LineString, MultiLineString, Polygon, MultiPolygon]
