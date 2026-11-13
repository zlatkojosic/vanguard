package print

import (
	"errors"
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
