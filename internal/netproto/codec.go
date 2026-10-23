package netproto

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"

	"nts/vanguard/internal/crypt"
)

// MapToLine encodes k=v pairs with & separators, matching Scala foldLeft order.
func MapToLine(data []KV) string {
	var b strings.Builder
	for i, kv := range data {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(kv.Key)
		b.WriteByte('=')
		b.WriteString(kv.Value)
	}
	return b.String()
}

type KV struct {
	Key, Value string
}

// LineToMap parses k=v&k2=v2. Empty values are kept as "".
func LineToMap(line string) map[string]string {
	result := make(map[string]string)
	if line == "" {
		return result
	}
	for _, item := range strings.Split(line, "&") {
		k, v, ok := strings.Cut(item, "=")
		if !ok {
			result[item] = ""
			continue
		}
		result[k] = v
	}
	return result
}

// EncodeLine appends checksum and applies SimpleCrypt.invert.
func EncodeLine(line string) string {
	line = toLegacy(line)
	cs := crypt.Checksum([]byte(line))
	withCS := fmt.Sprintf("%s&cs=%d", line, cs)
	return crypt.Invert(withCS)
}

// DecodeLine reverses invert and parses the map.
func DecodeLine(crypted string) map[string]string {
	return LineToMap(fromLegacy(crypt.Invert(crypted)))
}

// fromLegacy turns a decrypted reply into UTF-8. Legacy servers write text in
// Windows-1250; a reply that is already valid UTF-8 is left alone.
func fromLegacy(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	if out, err := charmap.Windows1250.NewDecoder().String(s); err == nil {
		return out
	}
	return s
}

// toLegacy encodes outgoing non-ASCII text as Windows-1250 bytes.
func toLegacy(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			if out, err := charmap.Windows1250.NewEncoder().String(s); err == nil {
				return out
			}
			break
		}
	}
	return s
}
