package print

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestWriteOSRequiresPrinter(t *testing.T) {
	for _, name := range []string{"", "  "} {
		j := &Job{Settings: Settings{PrinterName: name}, Content: "x"}
		if err := writeOS(j); !errors.Is(err, ErrNoPrinter) {
			t.Fatalf("printer %q: got %v", name, err)
		}
	}
}

func TestPrintErrorMessage(t *testing.T) {
	cause := errors.New("exit status 1")
	e := &PrintError{Printer: "EPSON", Err: cause, Output: "printer not found"}
	if !errors.Is(e, cause) {
		t.Fatal("PrintError must unwrap to the cause")
	}
	if got := e.Error(); got != `printer "EPSON": printer not found (exit status 1)` {
		t.Fatalf("got %q", got)
	}
}

func TestWindowsPrintScriptIsASCII(t *testing.T) {
	// PowerShell 5 reads a BOM-less script as ANSI, so any non-ASCII byte would be mangled
	for i := 0; i < len(windowsPrintScript); i++ {
		if windowsPrintScript[i] > 126 {
			t.Fatalf("non-ASCII byte at %d", i)
		}
	}
	for _, want := range []string{"`r", "`n", "$pd.Print()", "IsValid"} {
		if !strings.Contains(windowsPrintScript, want) {
			t.Fatalf("script lacks %q", want)
		}
	}
}

func TestWindowsPrintArgs(t *testing.T) {
	got := windowsPrintArgs("s.ps1", "r.txt", Settings{PrinterName: `\\SERVER\Kasa 1`, PageWidth: 80, PageScale: 0.8, LeftMargin: 2, TopMargin: 3})
	want := []string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", "s.ps1",
		"-Printer", `\\SERVER\Kasa 1`, "-Path", "r.txt", "-WidthMm", "80", "-Scale", "0.8", "-LeftMm", "2", "-TopMm", "3", "-Factor", "1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
	// unset or silly values fall back to the defaults
	d := windowsPrintArgs("s.ps1", "r.txt", Settings{PrinterName: "P"})
	if d[11] != "80" || d[13] != "0.8" {
		t.Fatalf("defaults: %q", d)
	}
}

func TestFontSizePresets(t *testing.T) {
	if fontFactor("") != 1 || fontFactor("Regular") != 1 || fontFactor("bogus") != 1 {
		t.Fatal("unknown and Regular must not change printing")
	}
	if fontFactor("small") >= 1 || fontFactor("LARGE") <= 1 {
		t.Fatal("small must shrink and large must grow")
	}
	// Small is a font factor, Large shortens the lines instead and keeps the factor at 1
	small := windowsPrintArgs("s.ps1", "r.txt", Settings{PrinterName: "P", FontSize: "Small"})
	large := windowsPrintArgs("s.ps1", "r.txt", Settings{PrinterName: "P", FontSize: "Large"})
	if small[len(small)-1] != "0.85" || large[len(large)-1] != "1" {
		t.Fatalf("small %q large %q", small, large)
	}
}

func TestNormalizeFontSize(t *testing.T) {
	for in, want := range map[string]string{"": "Regular", "Big": "Regular", "bogus": "Regular", "small": "Small", " LARGE ": "Large", "Regular": "Regular"} {
		if got := NormalizeFontSize(in); got != want {
			t.Fatalf("%q: got %q want %q", in, got, want)
		}
	}
}

func TestCupsFontArgs(t *testing.T) {
	if got := cupsFontArgs("Regular"); got != nil {
		t.Fatalf("regular must keep printer defaults: %q", got)
	}
	if got := cupsFontArgs("Large"); !reflect.DeepEqual(got, []string{"-o", "cpi=8.0", "-o", "lpi=4.8"}) {
		t.Fatalf("large: %q", got)
	}
	if got := cupsFontArgs("Small"); !reflect.DeepEqual(got, []string{"-o", "cpi=11.8", "-o", "lpi=7.1"}) {
		t.Fatalf("small: %q", got)
	}
}

func TestLargeShortensRowsForOSPrinterOnly(t *testing.T) {
	tmpl := NewBuilder().Line().Pattern('-').Template()
	rowLen := func(st Settings) int {
		j := &Job{Settings: st, Template: tmpl, Params: Params{}, Text: slipText("bs")}
		return len(strings.TrimRight(j.Rendered(), " \n"))
	}
	if got := rowLen(Settings{RowLen: 40}); got != 40 {
		t.Fatalf("regular: %d", got)
	}
	if got := rowLen(Settings{RowLen: 40, FontSize: "Small"}); got != 40 {
		t.Fatalf("small: %d", got)
	}
	if got := rowLen(Settings{RowLen: 40, FontSize: "Large"}); got != 32 {
		t.Fatalf("large: %d", got)
	}
	// fiscal and serial devices print in their own font, so the row length stays
	if got := rowLen(Settings{RowLen: 40, FontSize: "Large", UseFiscal: "true"}); got != 40 {
		t.Fatalf("fiscal: %d", got)
	}
	if got := rowLen(Settings{RowLen: 40, FontSize: "Large", UseSerial: "true"}); got != 40 {
		t.Fatalf("serial: %d", got)
	}
}
