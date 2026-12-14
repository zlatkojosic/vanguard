package print

import (
	"strings"
	"testing"
)

func TestRenderContainsBrand(t *testing.T) {
	tmpl := Receipt(TopupHeader("Eronet"), "topup")
	out := Render(tmpl, Params{"dts": "01.01.2026", "mn": "Shop", "pa": "Ulica 1", "amt": "10", "tid": "99", "phN": "061123"}, 30, slipText("bs"))
	if out == "" {
		t.Fatal("empty render")
	}
	if !contains(out, "Eronet") || !contains(out, "10") {
		t.Fatalf("render: %s", out)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || search(s, sub))
}

func search(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestDrawLineWrapsByCharactersNotBytes(t *testing.T) {
	tmpl := NewBuilder().Line().Text("čćžšđ čćžšđ čćžšđ").Template()
	if got, want := Render(tmpl, Params{}, 17, slipText("bs")), "čćžšđ čćžšđ čćžšđ \n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSumReportColumnsAreSeparated(t *testing.T) {
	p := Params{"mn": "M", "pa": "A", "rh": "09.11.2026.", "fromTime": "00:00", "toTime": "23:59", "sum3": "34999", "rf": "x",
		"i1.1": "xBon", "i1.2": "3", "i1.3": "34999", "i2.1": "ERONET Topup", "i2.2": "12", "i2.3": "1234.50"}
	got := Render(SumReport(), p, 30, slipText("bs"))
	for _, want := range []string{"xBon             3     34999 \n", "ERONET Topup    12   1234.50 \n"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

func TestDetailReportColumnsAreSeparated(t *testing.T) {
	p := Params{"mn": "M", "pa": "A", "rh": "09.11.2026.", "fromTime": "00:00", "toTime": "23:59", "sum1": "3", "sum2": "35000", "rf": "x",
		"i1.1": "201000010855", "i1.2": "19999", "i1.3": "11:34",
		"i2.1": "201000010977", "i2.2": "5000", "i2.3": "12:01",
		"i3.1": "201000011038", "i3.2": "10000", "i3.3": "12:05"}
	got := Render(DetailReport(), p, 30, slipText("bs"))
	for _, want := range []string{
		"201000010855  19999    11:34 \n",
		"201000010977   5000    12:01 \n",
		"201000011038  10000    12:05 \n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

func TestReportColumnsNeverRunTogether(t *testing.T) {
	// a long name and a huge amount must still leave a space between columns
	p := Params{"mn": "M", "pa": "A", "sum3": "1", "i1.1": "A VERY LONG OPERATOR NAME", "i1.2": "99999", "i1.3": "1234567.00"}
	got := Render(SumReport(), p, 30, slipText("bs"))
	if !strings.Contains(got, "A VERY LONG  99999 1234567.00 \n") {
		t.Errorf("columns ran together:\n%s", got)
	}
}

func TestWeekReport(t *testing.T) {
	p := Params{"dn": "DISTRIBUTER", "da": "Ulica 1", "dt": "033/111", "pn": "KUPAC", "pa": "BB", "f": "02.11.2026.", "t": "08.11.2026.",
		"bn1": "Banka", "ba1": "123-456", "sum2": "226.00", "rf": "x", "i1.1": "xBon", "i1.2": "216.00", "i2.1": "Mtel", "i2.2": "10.00"}
	got := Render(WeekReport(), p, 30, slipText("bs"))
	for _, want := range []string{"DISTRIBUTER", "Tel: 033/111", "02.11.2026. - 08.11.2026.", "xBon", "216.00", "Ukupan iznos: 226.00"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}
