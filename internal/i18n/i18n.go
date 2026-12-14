package i18n

import (
	"bufio"
	"bytes"
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

//go:embed lang_bs.properties
var langBS []byte

//go:embed lang_sr.properties
var langSR []byte

//go:embed lang_sr_cyrl.properties
var langSRCyrl []byte

//go:embed lang_sr_ekav.properties
var langSREkav []byte

//go:embed lang_sr_cyrl_ekav.properties
var langSRCyrlEkav []byte

//go:embed lang_hr.properties
var langHR []byte

//go:embed lang_en.properties
var langEN []byte

// Language codes, as used in prefs and in the "languages" list of Fulgor's operators.json.
// sr is Serbian ijekavian, sr-ekav Serbian ekavian. The Cyrillic variants are UI only:
// paper receipts stay Latin, see Translator.Print.
const (
	LangBS         = "bs"
	LangSR         = "sr"
	LangSRCyrl     = "sr-cyrl"
	LangSREkav     = "sr-ekav"
	LangSRCyrlEkav = "sr-cyrl-ekav"
	LangHR         = "hr"
	LangEN         = "en"
)

// DefaultLang is used when nothing else is chosen, and supplies keys a pack lacks.
const DefaultLang = LangBS

// DefaultCurrency is used for the {cur} placeholder until Fulgor supplies one.
const DefaultCurrency = "KM"

type Lang struct {
	ID, Label string
}

// Languages returns every language the application ships, default first.
func Languages() []Lang {
	return []Lang{
		{ID: LangBS, Label: "Bosanski"},
		{ID: LangSR, Label: "Srpski (ijekavica)"},
		{ID: LangSRCyrl, Label: "Српски (ијекавица)"},
		{ID: LangSREkav, Label: "Srpski (ekavica)"},
		{ID: LangSRCyrlEkav, Label: "Српски (екавица)"},
		{ID: LangHR, Label: "Hrvatski"},
		{ID: LangEN, Label: "English"},
	}
}

// Label returns the display name of a language code, or the code itself when unknown.
func Label(code string) string {
	for _, l := range Languages() {
		if l.ID == code {
			return l.Label
		}
	}
	return code
}

// Parse resolves a language code or alias. It reports false for unknown codes.
func Parse(code string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "bs", "bos", "bosnian":
		return LangBS, true
	case "sr", "srb", "serbian":
		return LangSR, true
	case "sr-cyrl", "sr_cyrl", "sr-cyrillic", "src", "cyrillic", "sr-rs-cyrl":
		return LangSRCyrl, true
	case "sr-ekav", "sr_ekav":
		return LangSREkav, true
	case "sr-cyrl-ekav", "sr_cyrl_ekav":
		return LangSRCyrlEkav, true
	case "hr", "hrv", "cro", "croatian":
		return LangHR, true
	case "en", "eng", "english":
		return LangEN, true
	default:
		return "", false
	}
}

// Normalize is Parse with unknown codes mapped to DefaultLang.
func Normalize(code string) string {
	if id, ok := Parse(code); ok {
		return id
	}
	return DefaultLang
}

// Allowed resolves a configured language list, keeping its order and dropping unknown
// codes and duplicates. An empty result means no restriction: every language.
func Allowed(codes []string) []string {
	var out []string
	for _, c := range codes {
		if id, ok := Parse(c); ok && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		for _, l := range Languages() {
			out = append(out, l.ID)
		}
	}
	return out
}

// Choose returns the saved language when it is allowed, otherwise the first allowed one.
func Choose(saved string, allowed []string) string {
	if id, ok := Parse(saved); ok && slices.Contains(allowed, id) {
		return id
	}
	if len(allowed) > 0 {
		return allowed[0]
	}
	return DefaultLang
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
			LangBS:         load(langBS),
			LangSR:         load(langSR),
			LangSRCyrl:     load(langSRCyrl),
			LangSREkav:     load(langSREkav),
			LangSRCyrlEkav: load(langSRCyrlEkav),
			LangHR:         load(langHR),
			LangEN:         load(langEN),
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
// single-byte code pages without Cyrillic, so Serbian Cyrillic prints in Latin script of
// the same variant (ijekavian or ekavian).
func (t *Translator) Print(key string, args ...any) string {
	lang := t.Lang()
	switch lang {
	case LangSRCyrl:
		lang = LangSR
	case LangSRCyrlEkav:
		lang = LangSREkav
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
