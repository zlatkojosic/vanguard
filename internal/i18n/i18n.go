package i18n

import (
	"bufio"
	"bytes"
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

//go:embed lang_sr.properties
var langSR []byte

//go:embed lang_sr_cyrl.properties
var langSRCyrl []byte

//go:embed lang_hr.properties
var langHR []byte

//go:embed lang_en.properties
var langEN []byte

const DefaultLang = "sr"

// LangSRCyrl is Serbian in Cyrillic script (UI only; paper receipts stay Latin, see Translator.Print).
const LangSRCyrl = "sr-cyrl"

// DefaultCurrency is used for the {cur} placeholder until Fulgor supplies one.
const DefaultCurrency = "KM"

type Lang struct {
	ID, Label string
}

func Languages() []Lang {
	return []Lang{
		{ID: "sr", Label: "Srpski"},
		{ID: LangSRCyrl, Label: "Српски (ћирилица)"},
		{ID: "hr", Label: "Hrvatski"},
		{ID: "en", Label: "English"},
	}
}

func Normalize(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "sr-cyrl", "sr_cyrl", "sr-cyrillic", "src", "cyrillic", "sr-rs-cyrl":
		return LangSRCyrl
	case "en", "eng", "english":
		return "en"
	case "hr", "hrv", "cro", "croatian":
		return "hr"
	case "sr", "srb", "bs", "bos", "bosnian", "serbian":
		return "sr"
	default:
		return DefaultLang
	}
}

type Translator struct {
	mu    sync.RWMutex
	lang  string
	cur   string
	packs map[string]map[string]string
}

func New() *Translator {
	t := &Translator{
		lang: DefaultLang,
		packs: map[string]map[string]string{
			"sr":       load(langSR),
			LangSRCyrl: load(langSRCyrl),
			"hr":       load(langHR),
			"en":       load(langEN),
		},
	}
	return t
}

func (t *Translator) Lang() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lang
}

func (t *Translator) SetLang(code string) {
	t.mu.Lock()
	t.lang = Normalize(code)
	t.mu.Unlock()
}

// SetCurrency sets the text substituted for the {cur} placeholder in messages.
// Empty restores DefaultCurrency.
func (t *Translator) SetCurrency(c string) {
	c = strings.TrimSpace(c)
	if c == "" {
		c = DefaultCurrency
	}
	t.mu.Lock()
	t.cur = c
	t.mu.Unlock()
}

func (t *Translator) Translate(key string) string {
	return t.T(key)
}

func (t *Translator) T(key string, args ...any) string {
	t.mu.RLock()
	lang := t.lang
	t.mu.RUnlock()
	return t.translate(lang, key, args...)
}

func (t *Translator) translate(lang, key string, args ...any) string {
	if key == "" {
		return ""
	}
	t.mu.RLock()
	cur := t.cur
	packs := t.packs
	t.mu.RUnlock()
	msg, ok := lookup(packs, lang, key)
	if !ok {
		msg = key
	}
	if len(args) > 0 {
		msg = fmt.Sprintf(msg, args...)
	}
	if cur == "" {
		cur = DefaultCurrency
	}
	return strings.ReplaceAll(msg, "{cur}", cur)
}

// Print translates text that goes on paper. Receipt printers and fiscal devices use
// single-byte code pages without Cyrillic, so Serbian Cyrillic prints in Latin script.
func (t *Translator) Print(key string, args ...any) string {
	lang := t.Lang()
	if lang == LangSRCyrl {
		lang = DefaultLang
	}
	return t.translate(lang, key, args...)
}

func lookup(packs map[string]map[string]string, lang, key string) (string, bool) {
	if p := packs[lang]; p != nil {
		if v, ok := p[key]; ok {
			return v, true
		}
	}
	if lang != DefaultLang {
		if p := packs[DefaultLang]; p != nil {
			if v, ok := p[key]; ok {
				return v, true
			}
		}
	}
	return "", false
}

func load(data []byte) map[string]string {
	out := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		out[strings.TrimSpace(k)] = unescape(v)
	}
	return out
}

func unescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 'u':
				if i+5 < len(s) {
					r, err := strconv.ParseInt(s[i+2:i+6], 16, 32)
					if err == nil {
						b.WriteRune(rune(r))
						i += 5
						continue
					}
				}
			case 'n':
				b.WriteByte('\n')
				i++
				continue
			default:
				b.WriteByte(s[i+1])
				i++
				continue
			}
		}
		b.WriteByte(s[i])
	}
	if !utf8.ValidString(b.String()) {
		return s
	}
	return b.String()
}
