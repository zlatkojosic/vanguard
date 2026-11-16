package i18n

import (
	"strings"
	"testing"
)

func TestTranslateFallback(t *testing.T) {
	tr := New()
	if got := tr.T("chrome.login"); got != "Prijava" {
		t.Fatalf("sr login: %q", got)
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
	latin, cyrl := load(langSR), load(langSRCyrl)
	for k, v := range latin {
		cv, ok := cyrl[k]
		if !ok {
			t.Errorf("key %q missing from the Cyrillic pack", k)
			continue
		}
		if strings.Count(v, "%") != strings.Count(cv, "%") || strings.Count(v, "{cur}") != strings.Count(cv, "{cur}") {
			t.Errorf("key %q: format verbs differ: %q vs %q", k, v, cv)
		}
	}
	for k, v := range cyrl {
		for _, r := range v {
			if strings.ContainsRune("čćžšđČĆŽŠĐ", r) {
				t.Errorf("key %q still has Latin diacritics: %q", k, v)
				break
			}
		}
	}
}

func TestPrintStaysLatinForCyrillic(t *testing.T) {
	tr := New()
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
