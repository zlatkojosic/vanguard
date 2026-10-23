package netproto

import (
	"testing"

	"nts/vanguard/internal/crypt"
)

func TestDecodeLineLegacyWindows1250(t *testing.T) {
	// "pa=čćžšđČĆŽĐŠ" as the legacy server sends it: cp1250 bytes, then cipher.
	plain := "pa=" + string([]byte{0xE8, 0xE6, 0x9E, 0x9A, 0xF0, 0xC8, 0xC6, 0x8E, 0xD0, 0x8A})
	if m := DecodeLine(crypt.Invert(plain)); m["pa"] != "čćžšđČĆŽĐŠ" {
		t.Fatalf("pa %q", m["pa"])
	}
	if m := DecodeLine(crypt.Invert("pa=čćž")); m["pa"] != "čćž" {
		t.Fatalf("utf8 reply changed: %q", m["pa"])
	}
}

func TestEncodeLineSendsWindows1250(t *testing.T) {
	got := crypt.Invert(EncodeLine("n=č"))
	if want := "n=\xe8"; len(got) < len(want) || got[:len(want)] != want {
		t.Fatalf("got % x", got)
	}
}

func TestMapRoundTrip(t *testing.T) {
	kvs := []KV{{"tsN", "1"}, {"pass", "111"}, {"com", "gV"}}
	line := MapToLine(kvs)
	if line != "tsN=1&pass=111&com=gV" {
		t.Fatalf("line: %q", line)
	}
	m := LineToMap(line)
	if m["tsN"] != "1" || m["pass"] != "111" || m["com"] != "gV" {
		t.Fatalf("map: %#v", m)
	}
}

func TestEmptyValue(t *testing.T) {
	m := LineToMap("err=&foo=bar")
	if m["err"] != "" {
		t.Fatalf("empty value: %q", m["err"])
	}
	if m["foo"] != "bar" {
		t.Fatalf("foo: %q", m["foo"])
	}
}

func TestEncodeDecode(t *testing.T) {
	line := "tsN=abc&com=gV"
	enc := EncodeLine(line)
	m := DecodeLine(enc)
	if m["tsN"] != "abc" || m["com"] != "gV" {
		t.Fatalf("decoded %#v", m)
	}
}
