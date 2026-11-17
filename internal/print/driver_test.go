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
		"-Printer", `\\SERVER\Kasa 1`, "-Path", "r.txt", "-WidthMm", "80", "-Scale", "0.8", "-LeftMm", "2", "-TopMm", "3"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
	// unset or silly values fall back to the defaults
	d := windowsPrintArgs("s.ps1", "r.txt", Settings{PrinterName: "P"})
	if d[11] != "80" || d[13] != "0.8" {
		t.Fatalf("defaults: %q", d)
	}
}
