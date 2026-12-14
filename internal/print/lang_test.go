package print

import (
	"strings"
	"testing"

	"nts/vanguard/internal/i18n"
)

// slipText is the receipt wording of one application language, as the POS prints it.
func slipText(lang string) Translate {
	tr := i18n.New()
	tr.SetLang(lang)
	return tr.Print
}

func TestEveryReceiptIsWordedInEveryLanguage(t *testing.T) {
	xbon, _ := SetFor("xBon")
	templates := map[string]*Template{
		"xbon recharge": xbon.Recharge, "xbon short": xbon.Short, "xbon charge": xbon.Charge, "xbon last": xbon.Last,
		"sum": SumReport(), "detail": DetailReport(), "week": WeekReport(),
		"sale": Receipt(SaleHeader(), "topup"),
	}
	for _, kind := range []string{"topup", "voucher", "charge", "last"} {
		templates["generic "+kind] = Receipt(VoucherHeader("Mtel"), kind)
	}
	for _, l := range i18n.Languages() {
		for name, tmpl := range templates {
			got := Render(tmpl, Params{}, 40, slipText(l.ID))
			for _, leak := range []string{"print.", "report.", "%!", "%s"} {
				if strings.Contains(got, leak) {
					t.Errorf("%s %s contains %q:\n%s", l.ID, name, leak, got)
				}
			}
		}
	}
}

func TestReceiptFollowsLanguage(t *testing.T) {
	set, _ := SetFor("xBon")
	cases := []struct {
		lang, valid, price string
	}{
		{"bs", "Neaktivirani kod vrijedi do:", "Cijena"},
		{"sr", "Neaktivirani kod vrijedi do:", "Cijena"},
		{"sr-cyrl", "Neaktivirani kod vrijedi do:", "Cijena"},
		{"sr-ekav", "Neaktivirani kod važi do:", "Cena"},
		{"sr-cyrl-ekav", "Neaktivirani kod važi do:", "Cena"},
		{"hr", "Neaktivirani kod vrijedi do:", "Cijena"},
		{"en", "Unused code valid until:", "Price"},
	}
	for _, c := range cases {
		got := Render(set.Recharge, xbonParams, 32, slipText(c.lang))
		for _, want := range []string{c.valid, c.price} {
			if !strings.Contains(got, want) {
				t.Errorf("%s: missing %q in\n%s", c.lang, want, got)
			}
		}
	}
}
