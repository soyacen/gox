package clickhousex

import (
	"bytes"
	"net/netip"
	"testing"
)

func TestIPConversions(t *testing.T) {
	var v4 IPv4
	if err := v4.Scan(uint64(0x01020304)); err != nil || v4.Addr.String() != "1.2.3.4" {
		t.Fatalf("ipv4 uint: %+v %v", v4, err)
	}
	var packed IPv4
	if err := packed.Scan([]byte{192, 168, 1, 1}); err != nil || packed.Addr != netip.MustParseAddr("192.168.1.1") {
		t.Fatalf("ipv4 packed: %+v %v", packed, err)
	}
	if _, err := ParseIPv4("1.2.3"); err == nil {
		t.Fatal("ParseIPv4 accepted invalid")
	}
	if MustParseIPv4("10.0.0.1").Addr.String() != "10.0.0.1" {
		t.Fatal("MustParseIPv4")
	}
	var v6 IPv6
	if err := v6.Scan(netip.MustParseAddr("2001:db8::1")); err != nil || v6.Addr.String() != "2001:db8::1" {
		t.Fatalf("ipv6 addr: %+v %v", v6, err)
	}
	raw := netip.MustParseAddr("2001:db8::1").As16()
	var packed6 IPv6
	if err := packed6.Scan(raw[:]); err != nil || packed6.Addr != v6.Addr {
		t.Fatalf("ipv6 packed: %+v %v", packed6, err)
	}
	if _, err := ParseIPv6("::ffff:192.168.1.1"); err != nil {
		t.Fatalf("mapped ipv6: %v", err)
	}
}

func TestUUIDBinaryAndParsing(t *testing.T) {
	const s = "550e8400-e29b-41d4-a716-446655440000"
	u, err := ParseUUID(s)
	if err != nil || u.String() != s {
		t.Fatalf("parse: %+v %v", u, err)
	}
	packed := u.Bin()
	if len(packed) != 16 {
		t.Fatalf("bin len = %d", len(packed))
	}
	var scanned UUID
	if err := scanned.Scan(packed); err != nil || scanned.UUID != u.UUID {
		t.Fatalf("scan packed: %+v %v", scanned, err)
	}
	var fromArray UUID
	var a [16]byte
	copy(a[:], packed)
	if err := fromArray.Scan(a); err != nil || fromArray.UUID != u.UUID {
		t.Fatalf("scan array: %+v %v", fromArray, err)
	}
	if MustParseUUID(s).UUID != u.UUID {
		t.Fatal("MustParseUUID")
	}
	arr := u.Bytes()
	if !bytes.Equal(arr[:], packed) {
		t.Fatal("Bytes mismatch")
	}
	if NewUUID().String() == "" || NewUUIDV4().String() == "" || NewUUIDV7().String() == "" {
		t.Fatal("new uuid is empty")
	}
}

func TestBigIntAndDecimalAliases(t *testing.T) {
	var d Decimal32
	if err := d.Scan("1.5e3"); err != nil || d.String() != "1500" {
		t.Fatalf("decimal scientific: %v %v", d, err)
	}
	var d2 Decimal256
	if err := d2.UnmarshalJSON([]byte(`"123.4500"`)); err != nil || d2.String() != "123.4500" {
		t.Fatalf("decimal json string: %v %v", d2, err)
	}
	var u UInt512
	if err := u.Scan("13407807929942597099574024998205846127479365820592393377723561443721764030073546976801874298166903427690031858186486050853753882811946569946433649006084095"); err != nil {
		t.Fatalf("uint512 max: %v", err)
	}
	if _, err := u.Value(); err != nil {
		t.Fatalf("uint512 value: %v", err)
	}
	var over UInt512
	if err := over.Scan("13407807929942597099574024998205846127479365820592393377723561443721764030073546976801874298166903427690031858186486050853753882811946569946433649006084096"); err == nil {
		t.Fatal("UInt512 accepted out of range")
	}
}
