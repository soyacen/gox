package clickhousex

import (
	"testing"
	"time"
)

func TestDateAndDateTime(t *testing.T) {
	var d Date32
	if err := d.Scan("2024-02-29"); err != nil || d.Time.Format("2006-01-02") != "2024-02-29" {
		t.Fatalf("date: %+v %v", d, err)
	}
	if _, err := ParseDate("bad"); err == nil {
		t.Fatal("ParseDate accepted invalid input")
	}

	loc := time.FixedZone("UTC+8", 8*3600)
	var dt DateTime64
	if err := dt.Scan("2024-01-02 03:04:05.123456789 +08:00"); err != nil {
		t.Fatalf("datetime offset: %v", err)
	}
	if !dt.Time.Equal(time.Date(2024, 1, 2, 3, 4, 5, 123456789, loc)) {
		t.Fatalf("datetime = %v", dt.Time)
	}
	var fromTime DateTime
	src := time.Date(2024, 1, 2, 3, 4, 5, 0, loc)
	if err := fromTime.Scan(src); err != nil || !fromTime.Time.Equal(src) {
		t.Fatalf("time.Time scan: %+v %v", fromTime, err)
	}
	var rfc DateTime
	if err := rfc.UnmarshalJSON([]byte(`"2024-01-02T03:04:05Z"`)); err != nil {
		t.Fatalf("rfc3339: %v", err)
	}
	if rfc.Time.UTC().Format(time.RFC3339) != "2024-01-02T03:04:05Z" {
		t.Fatalf("rfc3339 value = %v", rfc.Time)
	}
}

func TestTimeNormalizationAndRange(t *testing.T) {
	var tm Time
	if err := tm.Scan("25:70:70"); err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if tm.Duration != 26*time.Hour+11*time.Minute+10*time.Second {
		t.Fatalf("duration = %v", tm.Duration)
	}
	var max Time
	if err := max.Scan("999:59:59.999999999"); err != nil {
		t.Fatalf("max: %v", err)
	}
	if max.Duration != maxClickHouseTime {
		t.Fatalf("max duration = %v", max.Duration)
	}
	var bad Time
	if err := bad.Scan("999:60:00"); err == nil {
		t.Fatal("expected out of range")
	}
	var jsonTime Time
	if err := jsonTime.UnmarshalJSON([]byte(`"-00:00:01.5"`)); err != nil {
		t.Fatalf("json negative: %v", err)
	}
	if jsonTime.Duration != -(time.Second + 500*time.Millisecond) {
		t.Fatalf("json negative duration = %v", jsonTime.Duration)
	}
}
