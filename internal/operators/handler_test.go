package operators

import (
	"strings"
	"testing"

	"nts/vanguard/internal/i18n"
	"nts/vanguard/internal/print"
)

func TestDecodeEncode(t *testing.T) {
	cases := []Action{
		{Kind: ActNav, Target: "aircache.code"},
		{Kind: ActTheme, Target: "theme3.css"},
		{Kind: ActLang, Target: "en"},
		{Kind: ActReport, Target: "report.sum", Arg: "rsA", Extra: "sum"},
		{Kind: ActLast, Target: "eronet:topup"},
		{Kind: ActBuy, Target: "10"},
		{Kind: ActCode, Target: "100019"},
		{Kind: ActCmd, Target: "pending"},
		{Kind: ActCmd, Target: "copy"},
		{Kind: ActCmd, Target: "lampLast", Arg: "sL"},
		{Kind: ActCmd, Target: "storno", Arg: "tid-1"},
		{Kind: ActCmd, Target: "reportShow"},
		{Kind: ActCmd, Target: "reportPrint"},
	}
	for _, want := range cases {
		got := Decode(Encode(want))
		if got != want {
			t.Errorf("roundtrip %v: got %+v", Encode(want), got)
		}
	}
}

func TestDecodeLegacy(t *testing.T) {
	if got := Decode("acPending"); got.Kind != ActCmd || got.Target != "pending" {
		t.Fatalf("acPending: %+v", got)
	}
	if got := Decode("go:lampica.home"); got.Kind != ActNav || got.Target != "lampica.home" {
		t.Fatalf("go: %+v", got)
	}
}

func TestOperatorViews(t *testing.T) {
	home := View("eronet.home", Keys)
	if home.Kind != "menu" || len(home.Items) != 2 {
		t.Fatalf("eronet.home: %+v", home)
	}
	if home.Items[0].ID != "go:eronet.topup" || home.Items[1].ID != "go:eronet.voucher" {
		t.Fatalf("eronet.home items: %+v", home.Items)
	}

	mtel := View("mtel.topup", Keys)
	if mtel.Kind != "menu" || mtel.Items[0].ID != "go:mtel.topup.recharge" {
		t.Fatalf("mtel.topup: %+v", mtel)
	}

	voucher := View("xbon.voucher.recharge", Keys)
	if voucher.Kind != "menu" || len(voucher.Items) != 6 {
		t.Fatalf("xbon amounts: %+v", voucher)
	}
	if voucher.Items[0].ID != "amt:5" {
		t.Fatalf("first amount: %s", voucher.Items[0].ID)
	}

	over := ApplyOverlay("xbon.voucher.recharge", voucher, Overlay{
		Currency: "EUR",
		Amounts:  map[string][]int{"xBon": {10, 20}},
	})
	if len(over.Items) != 3 || over.Items[2].ID != "go:xbon.voucher.custom" || over.Items[0].ID != "amt:10" || over.Items[0].Title != "10 EUR" {
		t.Fatalf("overlay: %+v", over)
	}

	lamp := View("lampica.home", Keys)
	if lamp.Kind != "menu" || len(lamp.Items) != 8 {
		t.Fatalf("lampica.home: %+v", lamp)
	}

	air := View("aircache.home", Keys)
	if air.Kind != "menu" {
		t.Fatalf("aircache.home kind %s", air.Kind)
	}
	found := false
	for _, it := range air.Items {
		if it.ID == "go:aircache.code" {
			found = true
		}
	}
	if !found {
		t.Fatalf("aircache.home missing code tile: %+v", air.Items)
	}

	sale := View("sale.home", Keys)
	if sale.Items[0].ID != "go:sale.sell" {
		t.Fatalf("sale.home: %+v", sale.Items)
	}

	bin := View("binbin.voucher.recharge", Keys)
	if bin.Columns != 2 || bin.Items[0].ID != "bin:100019" {
		t.Fatalf("binbin products: %+v", bin)
	}

	if Title("lampica.manual", Keys) != "title.lampica.manual" {
		t.Fatalf("title: %q", Title("lampica.manual", Keys))
	}
}

func TestLookupOrder(t *testing.T) {
	if _, ok := Lookup("sale.home").(saleOp); !ok {
		t.Fatalf("sale.home handler %T", Lookup("sale.home"))
	}
	if _, ok := Lookup("xbon.sms.charge").(xbonSMSOp); !ok {
		t.Fatalf("xbon.sms.charge handler %T", Lookup("xbon.sms.charge"))
	}
	if _, ok := Lookup("eronet.home").(genericOp); !ok {
		t.Fatalf("eronet.home handler %T", Lookup("eronet.home"))
	}
}

func TestXBonCustomAmount(t *testing.T) {
	custom := View("xbon.voucher.custom", Keys)
	if custom.Kind != "form" || len(custom.Fields) != 1 || custom.Fields[0].Name != "amt" || custom.Fields[0].Numeric != "int" {
		t.Fatalf("xbon custom: %+v", custom)
	}
	if _, ok := Lookup("xbon.voucher.custom").(genericOp); !ok {
		t.Fatalf("xbon.voucher.custom handler %T", Lookup("xbon.voucher.custom"))
	}
}

func TestValidCustomAmount(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"", false}, {"0", false}, {"1", true}, {"200", true}, {"201", false}, {"5.5", false}, {"-3", false}, {"abc", false},
	} {
		if got := validCustomAmount(tc.in, 1, 200); got != tc.want {
			t.Errorf("validCustomAmount(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestStornoNextToRecharge(t *testing.T) {
	for _, id := range []string{"xbon.voucher", "eronet.topup", "eronet.voucher"} {
		s := View(id, Keys)
		if len(s.Items) < 2 || s.Items[0].ID != "go:"+id+".recharge" {
			t.Fatalf("%s: %+v", id, s.Items)
		}
		if f, _, _ := FlowByRoute(id); f.HasCharge && s.Items[1].ID != "go:"+id+".charge" {
			t.Errorf("%s: storno not second: %+v", id, s.Items)
		}
	}
}

func TestOverlayCustomRange(t *testing.T) {
	for _, tc := range []struct {
		name           string
		ov             Overlay
		wantLo, wantHi int
	}{
		{"defaults", Overlay{}, 1, 200},
		{"server both", Overlay{Limits: map[string]Limit{"xBon": {Min: 2, Max: 100}}}, 2, 100},
		{"server max only", Overlay{Limits: map[string]Limit{"xBon": {Max: 50}}}, 1, 50},
		{"other service", Overlay{Limits: map[string]Limit{"mtel": {Max: 5}}}, 1, 200},
	} {
		if lo, hi := tc.ov.CustomRange("xBon", 1, 200); lo != tc.wantLo || hi != tc.wantHi {
			t.Errorf("%s: got %d-%d, want %d-%d", tc.name, lo, hi, tc.wantLo, tc.wantHi)
		}
	}
}

func TestXBonFlowUsesDedicatedTemplates(t *testing.T) {
	f, _, ok := FlowByRoute("xbon.voucher.recharge")
	if !ok {
		t.Fatal("no xbon flow")
	}
	p := print.Params{"mn": "M", "pa": "A", "dts": "D", "amt": "5.00", "vc": "39830010296385", "vsn": "S1", "tid": "7", "edt": "01.01.2027."}
	full := print.Render(f.Full(), p, 32, i18n.New().Print)
	short := print.Render(f.Short(), p, 32, i18n.New().Print)
	if !strings.Contains(full, "3983 0010 296 385") || !strings.Contains(full, "Neaktivirani kod vrijedi do:") {
		t.Fatalf("customer slip: %q", full)
	}
	if strings.Contains(short, "3983") || !strings.Contains(short, "Ovo je slip za trgovca i") || !strings.Contains(short, "S1") {
		t.Fatalf("merchant slip: %q", short)
	}
	if full == short {
		t.Fatal("customer and merchant slips must differ")
	}
}

func TestCustomAmountScreenTitle(t *testing.T) {
	if got := Title("xbon.voucher.custom", Keys); got != "XBon Voucher ui.enter_amount" {
		t.Fatalf("title %q", got)
	}
}

func TestXBonSMSCustomAmount(t *testing.T) {
	sc := ApplyOverlay("xbon.sms.recharge", View("xbon.sms.recharge", Keys), Overlay{})
	last := sc.Items[len(sc.Items)-1]
	if last.ID != "go:xbon.sms.custom" {
		t.Fatalf("last item %+v", last)
	}
	if v := View("xbon.sms.custom", Keys); v.Kind != "form" || len(v.Fields) != 1 || v.Fields[0].Name != "amt" {
		t.Fatalf("custom view %+v", v)
	}
	if got := Title("xbon.sms.recharge", Keys); got != "XBon SMS ui.recharge" {
		t.Fatalf("recharge title %q", got)
	}
	if got := Title("xbon.sms.custom", Keys); got != "XBon SMS ui.enter_amount" {
		t.Fatalf("custom title %q", got)
	}
}

func TestXBonSMSCustomAmountRange(t *testing.T) {
	rt := &toastRT{ov: Overlay{Limits: map[string]Limit{"xBon": {Min: 2, Max: 50}}}}
	Lookup("xbon.sms.custom").Submit("xbon.sms.custom", map[string]string{"amt": "51"}, rt)
	Lookup("xbon.sms.custom").Submit("xbon.sms.custom", map[string]string{"amt": "abc"}, rt)
	if len(rt.toasts) != 2 || rt.toasts[0] != "toast.amount_range" || rt.toasts[1] != "toast.invalid_amount" {
		t.Fatalf("toasts %v", rt.toasts)
	}
}
