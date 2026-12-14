package print

import (
	"strings"
	"testing"
)

var xbonParams = Params{
	"dts":   "23.10.2026./10:02:13",
	"mn":    "TEST KUPAC TT čćžšđČĆŽĐŠ",
	"pa":    "MEĐUGORJE BB",
	"amt":   "5.00",
	"vc":    "39830010296385",
	"vsn":   "101017556248",
	"tid":   "10164242309352",
	"edt":   "23.10.2027.",
	"pm1":   "0c: xBon-om možete dopuniti OLX.",
	"pm2":   "1c: Xbon-om možete dopuniti SVEX.",
	"info1": "Informacije na:www.sistemx.ba",
}

// Expected output is the legacy PC app slip (stara pc app), at row length 32.
func TestXBonCustomerSlipMatchesLegacy(t *testing.T) {
	set, ok := SetFor("xBon")
	if !ok {
		t.Fatal("no xBon set")
	}
	want := "              xBon \n" +
		"TEST KUPAC TT \n" +
		"čćžšđČĆŽĐŠ,MEĐUGORJE BB \n" +
		"      23.10.2026./10:02:13 \n" +
		"          xBon 5.00 KM \n" +
		"              Kod: \n" +
		"       3983 0010 296 385 \n" +
		"  Serijski broj: 101017556248 \n" +
		"         ID transakcije \n" +
		"         10164242309352 \n" +
		"  Neaktivirani kod vrijedi do: \n" +
		"          23.10.2027. \n" +
		" Informacije na:www.sistemx.ba \n" +
		"         Cijena  5.00KM \n" +
		"  xBon-om možete dopuniti OLX. \n" +
		" Xbon-om možete dopuniti SVEX. \n"
	if got := Render(set.Recharge, xbonParams, 32, slipText("bs")); got != want {
		t.Fatalf("customer slip\n got:\n%q\nwant:\n%q", got, want)
	}
}

func TestXBonMerchantSlipMatchesLegacy(t *testing.T) {
	set, _ := SetFor("xBon")
	want := "              xBon \n" +
		"    Ovo je slip za trgovca i \n" +
		"  ne moze se prodavati kao bon \n" +
		"TEST KUPAC TT \n" +
		"čćžšđČĆŽĐŠ,MEĐUGORJE BB \n" +
		"      23.10.2026./10:02:13 \n" +
		"          xBon 5.00 KM \n" +
		"  Serijski broj: 101017556248 \n" +
		"         ID transakcije \n" +
		"         10164242309352 \n"
	if got := Render(set.Short, xbonParams, 32, slipText("bs")); got != want {
		t.Fatalf("merchant slip\n got:\n%q\nwant:\n%q", got, want)
	}
}

func TestXBonChargeAndLast(t *testing.T) {
	set, _ := SetFor("xBon")
	p := Params{"mn": "M", "pa": "A", "dts": "D", "amt": "5.00", "stid": "111", "tid": "222", "vc": "39830010296385", "vsn": "S", "edt": "E"}
	charge := Render(set.Charge, p, 32, slipText("bs"))
	for _, s := range []string{"xBon storniranje vaucera", "xBon 5.00 KM", "ID stornirane transakcije", "111", "222"} {
		if !contains(charge, s) {
			t.Errorf("charge missing %q in %q", s, charge)
		}
	}
	last := Render(set.Last, p, 32, slipText("bs"))
	for _, s := range []string{"Kopija posljednjeg bona", "3983 0010 296 385", "Cijena"} {
		if !contains(last, s) {
			t.Errorf("last missing %q in %q", s, last)
		}
	}
}

func TestTringXMLKeepsDiacritics(t *testing.T) {
	body, _, enc := fiscalPayload("tring", "čćžšđ ČĆŽŠĐ", Settings{}, 7)
	if enc != "UTF-8" || !contains(body, "čćžšđ ČĆŽŠĐ") {
		t.Fatalf("enc=%s body=%s", enc, body)
	}
}

func TestReceiptCurrencyParam(t *testing.T) {
	set, _ := SetFor("xBon")
	p := Params{}
	for k, v := range xbonParams {
		p[k] = v
	}
	p["cur"] = "EUR"
	got := Render(set.Recharge, p, 32, slipText("bs"))
	for _, s := range []string{"xBon 5.00 EUR", "Cijena  5.00EUR"} {
		if !strings.Contains(got, s) {
			t.Errorf("missing %q in %q", s, got)
		}
	}
	if strings.Contains(got, "KM") {
		t.Errorf("unexpected KM in %q", got)
	}
}

func TestXBonInfoLinesComeFromParams(t *testing.T) {
	set, _ := SetFor("xBon")
	p := Params{}
	for k, v := range xbonParams {
		p[k] = v
	}
	delete(p, "info1")
	SetInfoLines(p, []string{"Prvi red", " ", "Tel: 033 123 456"})
	got := Render(set.Recharge, p, 32, slipText("bs"))
	if !strings.Contains(got, " Prvi red \n") || !strings.Contains(got, "Tel: 033 123 456 \n") {
		t.Fatalf("info lines missing:\n%q", got)
	}
	if strings.Contains(got, "sistemx") {
		t.Fatalf("hardcoded info still printed:\n%q", got)
	}
	delete(p, "info1")
	delete(p, "info2")
	if none := Render(set.Recharge, p, 32, slipText("bs")); strings.Contains(none, "Tel:") || strings.Contains(none, "\n \n") {
		t.Fatalf("no info lines expected, got:\n%q", none)
	}
}
