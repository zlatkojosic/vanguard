package i18n

import (
	"strings"
	"testing"
)

func TestTranslateFallback(t *testing.T) {
	tr := New()
	if got := tr.T("chrome.login"); got != "Prijava" {
		t.Fatalf("default login: %q", got)
	}
	if got := tr.T("chrome.back"); got != "Nazad" {
		t.Fatalf("sr back: %q", got)
	}
	tr.SetLang("en")
	if got := tr.T("chrome.login"); got != "Login" {
		t.Fatalf("en login: %q", got)
	}
	if got := tr.T("11"); got != "Wrong password!" {
		t.Fatalf("en err: %q", got)
	}
	tr.SetLang("hr")
	if got := tr.T("chrome.settings"); got != "Postavke" {
		t.Fatalf("hr settings: %q", got)
	}
	if got := tr.T("chrome.back"); got != "Natrag" {
		t.Fatalf("hr back: %q", got)
	}
	if got := tr.T("11"); got == "11" {
		t.Fatalf("hr should fall back for error 11")
	}
}

func TestFormat(t *testing.T) {
	tr := New()
	tr.SetLang("en")
	if got := tr.T("toast.language", "English"); got != "Language set to English" {
		t.Fatalf("format: %q", got)
	}
}

func TestNormalize(t *testing.T) {
	if Normalize("eng") != "en" || Normalize("srb") != "sr" {
		t.Fatalf("normalize")
	}
}

func TestCurrencyPlaceholder(t *testing.T) {
	tr := New()
	tr.SetLang("sr")
	cases := []struct{ cur, want string }{
		{"", "Iznos mora biti od 1 do 200 KM"},
		{"EUR", "Iznos mora biti od 1 do 200 EUR"},
		{" BAM ", "Iznos mora biti od 1 do 200 BAM"},
	}
	for _, c := range cases {
		tr.SetCurrency(c.cur)
		if got := tr.T("toast.amount_range", 1, 200); got != c.want {
			t.Errorf("cur %q: got %q want %q", c.cur, got, c.want)
		}
	}
	tr.SetCurrency("EUR")
	if got := tr.T("422"); got != "Iznos je manji od 1 EUR" {
		t.Errorf("422: %q", got)
	}
}

func TestSerbianCyrillic(t *testing.T) {
	tr := New()
	tr.SetLang("sr-cyrl")
	if tr.Lang() != LangSRCyrl {
		t.Fatalf("lang %q", tr.Lang())
	}
	if got := tr.T("chrome.login"); got != "Пријава" {
		t.Fatalf("login: %q", got)
	}
	if got := tr.T("report.week"); got != "Седмични извјештај" {
		t.Fatalf("week: %q", got)
	}
	// placeholders and format verbs survive transliteration
	if got := tr.T("ui.tx_sum", "5"); got != "Укупан износ: 5 KM" {
		t.Fatalf("tx_sum: %q", got)
	}
	if got := tr.T("toast.amount_range", 1, 200); got != "Износ мора бити од 1 до 200 KM" {
		t.Fatalf("amount_range: %q", got)
	}
}

func TestSerbianCyrillicCoversEveryLatinKey(t *testing.T) {
	pairs := map[string][2][]byte{
		"ijekavian": {langSR, langSRCyrl},
		"ekavian":   {langSREkav, langSRCyrlEkav},
	}
	for name, p := range pairs {
		latin, cyrl := load(p[0]), load(p[1])
		for k, v := range latin {
			if strings.HasPrefix(k, "print.") {
				continue // paper is always Latin, see Translator.Print
			}
			cv, ok := cyrl[k]
			if !ok {
				t.Errorf("%s: key %q missing from the Cyrillic pack", name, k)
				continue
			}
			checkVerbs(t, k, v, cv)
		}
		for k, v := range cyrl {
			if strings.ContainsAny(v, "čćžšđČĆŽŠĐ") {
				t.Errorf("%s: key %q still has Latin diacritics: %q", name, k, v)
			}
		}
	}
}

func checkVerbs(t *testing.T, key, a, b string) {
	t.Helper()
	for _, verb := range []string{"%s", "%d", "{cur}"} {
		if strings.Count(a, verb) != strings.Count(b, verb) {
			t.Errorf("key %q: %s differs: %q vs %q", key, verb, a, b)
		}
	}
}

func TestLatinPacksAreComplete(t *testing.T) {
	bs := load(langBS)
	// sr and sr-ekav cover everything; hr and en may borrow error codes from bs.
	full := map[string]map[string]string{"sr": load(langSR), "sr-ekav": load(langSREkav)}
	for name, pack := range full {
		for k := range bs {
			if _, ok := pack[k]; !ok {
				t.Errorf("%s: key %q missing", name, k)
			}
		}
	}
	for name, pack := range map[string]map[string]string{"sr": full["sr"], "sr-ekav": full["sr-ekav"], "hr": load(langHR), "en": load(langEN)} {
		for k, v := range bs {
			pv, ok := pack[k]
			if !ok {
				if strings.HasPrefix(k, "print.") || strings.HasPrefix(k, "report.") {
					t.Errorf("%s: ticket key %q missing", name, k)
				}
				continue
			}
			checkVerbs(t, k, v, pv)
		}
	}
}

func TestEkavianWording(t *testing.T) {
	tr := New()
	tr.SetLang("sr-ekav")
	if got := tr.T("report.month_missing_key"); got != "report.month_missing_key" {
		t.Fatalf("unknown key: %q", got)
	}
	if got := tr.T("report.lamp_month"); got != "Mesečni izveštaj" {
		t.Fatalf("latin: %q", got)
	}
	tr.SetLang("sr-cyrl-ekav")
	if got := tr.T("report.lamp_month"); got != "Месечни извештај" {
		t.Fatalf("cyrillic: %q", got)
	}
}

func TestAllowedAndChoose(t *testing.T) {
	all := Allowed(nil)
	if len(all) != len(Languages()) || all[0] != DefaultLang {
		t.Fatalf("no list must allow everything, default first: %v", all)
	}
	if got := Allowed([]string{"de", " "}); len(got) != len(all) {
		t.Fatalf("a list without known codes must allow everything: %v", got)
	}
	got := Allowed([]string{"sr-ekav", "xx", "EN", "eng"})
	if strings.Join(got, ",") != "sr-ekav,en" {
		t.Fatalf("allowed: %v", got)
	}
	for saved, want := range map[string]string{"": "sr-ekav", "en": "en", "hr": "sr-ekav", "junk": "sr-ekav"} {
		if c := Choose(saved, got); c != want {
			t.Errorf("Choose(%q) = %q, want %q", saved, c, want)
		}
	}
}

func TestPrintStaysLatinForCyrillic(t *testing.T) {
	tr := New()
	tr.SetLang("sr-cyrl-ekav")
	if got := tr.Print("report.detail"); got != "Detaljni izveštaj" {
		t.Fatalf("ekavian print: %q", got)
	}
	tr.SetLang("sr-cyrl")
	if got := tr.Print("report.detail"); got != "Detaljni izvještaj" {
		t.Fatalf("print: %q", got)
	}
	if got := tr.T("report.detail"); got != "Детаљни извјештај" {
		t.Fatalf("ui: %q", got)
	}
}

func TestNormalizeCyrillic(t *testing.T) {
	for _, in := range []string{"sr-Cyrl", "SR_CYRL", "src", "cyrillic"} {
		if got := Normalize(in); got != LangSRCyrl {
			t.Errorf("%q -> %q", in, got)
		}
	}
	if Normalize("sr") != "sr" {
		t.Error("sr must stay Latin")
	}
}
