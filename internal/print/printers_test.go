package print

import (
	"reflect"
	"testing"
)

func TestParsePrinterLines(t *testing.T) {
	// PowerShell output: names with spaces, a UNC network printer, duplicates, CRLF and a BOM
	out := "\ufeffBIXOLON SRP-330\r\n\\\\SERVER\\Kasa 1\r\n\r\nMicrosoft Print to PDF\r\nBIXOLON SRP-330\r\n"
	want := []string{"BIXOLON SRP-330", "Microsoft Print to PDF", "\\\\SERVER\\Kasa 1"}
	if got := parsePrinterLines(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	if got := parsePrinterLines("\r\n \r\n"); len(got) != 0 {
		t.Fatalf("blank input: %q", got)
	}
}

func TestParseLpstatAccepting(t *testing.T) {
	out := "BIXOLON_SRP_330 accepting requests since Mon Nov 16 10:00:00 2026\nHP_LaserJet accepting requests since Mon Nov 16 10:00:00 2026\n"
	want := []string{"BIXOLON_SRP_330", "HP_LaserJet"}
	if got := parseLpstatAccepting(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestParsePrinterLinesCaseInsensitiveDedupe(t *testing.T) {
	// the same network queue can come from Get-Printer, Win32_Printer and the registry
	out := "\\\\SERVER\\Kasa 1\r\n\\\\server\\kasa 1\r\nHP LaserJet\r\n"
	want := []string{"HP LaserJet", "\\\\SERVER\\Kasa 1"}
	if got := parsePrinterLines(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}
