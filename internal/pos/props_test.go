package pos

import (
	"os"
	"testing"

	"nts/vanguard/internal/store"
)

func TestLoadPropertiesKeepsSavedPrefs(t *testing.T) {
	dir := t.TempDir()
	wd, _ := os.Getwd()
	defer os.Chdir(wd)
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("app.properties", []byte("useFiscal=false\nprinterName=DEFAULT\npageWidth=80\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	st := store.NewMemory()
	st.PutString("useFiscal", "true")
	st.PutString("printerName", "MyPrinter")

	LoadProperties(st)

	if got := st.GetString("useFiscal", ""); got != "true" {
		t.Fatalf("useFiscal overwritten: %q", got)
	}
	if got := st.GetString("printerName", ""); got != "MyPrinter" {
		t.Fatalf("printerName overwritten: %q", got)
	}
	if got := st.GetInt("pageWidth", 0); got != 80 {
		t.Fatalf("unset key not seeded: %d", got)
	}
}
