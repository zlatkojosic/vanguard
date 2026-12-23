package print

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.bug.st/serial"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"
)

type Settings struct {
	UseFiscal     string
	UseSerial     string
	FiscalType    string
	SerialType    string
	PrinterName   string
	PrinterFolder string
	FileExt       string
	ComPort       string
	RowLen        int
	LeftMargin    int
	TopMargin     int
	PageWidth     int
	PageScale     float64
	FontSize      string // Small, Regular or Large (see fontFactor)
}

// Font size presets of the page settings; Regular is the default and leaves printing unchanged.
const (
	FontSmall   = "Small"
	FontRegular = "Regular"
	FontLarge   = "Large"
)

// FontSizes lists the presets in display order.
var FontSizes = []string{FontSmall, FontRegular, FontLarge}

// NormalizeFontSize maps a stored value to a preset name; anything unknown is Regular.
func NormalizeFontSize(size string) string {
	for _, o := range FontSizes {
		if strings.EqualFold(strings.TrimSpace(size), o) {
			return o
		}
	}
	return FontRegular
}

// fontFactor is the font size multiplier of a preset; unknown values mean Regular.
func fontFactor(size string) float64 {
	switch strings.ToLower(strings.TrimSpace(size)) {
	case "small":
		return 0.85
	case "large":
		return 1.25
	}
	return 1
}

// cupsFontArgs sizes plain text for lp and lpr: CUPS prints 10 characters and 6 lines per inch
// by default, so a font factor f means 10/f characters and 6/f lines per inch. Regular sends no
// options and keeps the printer defaults.
func cupsFontArgs(size string) []string {
	f := fontFactor(size)
	if f == 1 {
		return nil
	}
	n := func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }
	return []string{"-o", "cpi=" + n(10/f), "-o", "lpi=" + n(6/f)}
}

type Job struct {
	Settings Settings
	Template *Template
	Params   Params
	Text     Translate // wording for the template's labels
	Content  string
}

func (j *Job) Rendered() string {
	if j.Content != "" {
		return j.Content
	}
	row := j.Settings.RowLen
	if row <= 0 {
		row = 30
	}
	// Large print shrinks the line so the same page width gets a larger font; only the OS
	// printer path auto-fits the font to the longest line, fiscal and serial devices do not.
	if j.Settings.UseFiscal != "true" && j.Settings.UseSerial != "true" {
		if f := fontFactor(j.Settings.FontSize); f > 1 {
			row = max(int(float64(row)/f+0.5), 10)
		}
	}
	j.Content = Render(j.Template, j.Params, row, j.Text)
	return j.Content
}

func (j *Job) Execute() error {
	if j.Settings.UseFiscal == "true" {
		return writeFiscal(j)
	}
	if j.Settings.UseSerial == "true" {
		return writeSerial(j)
	}
	return writeOS(j)
}

// ErrNoPrinter is returned when no printer is configured; we never fall back to the OS default printer.
var ErrNoPrinter = errors.New("printer not configured")

func writeOS(j *Job) error {
	if strings.TrimSpace(j.Settings.PrinterName) == "" {
		return ErrNoPrinter
	}
	content := j.Rendered()
	tmp, err := os.CreateTemp("", "vanguard-print-*.txt")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("lpr", append([]string{"-P", j.Settings.PrinterName}, append(cupsFontArgs(j.Settings.FontSize), tmp.Name())...)...)
	case "linux":
		cmd = exec.Command("lp", append([]string{"-d", j.Settings.PrinterName}, append(cupsFontArgs(j.Settings.FontSize), tmp.Name())...)...)
	case "windows":
		return printWindows(tmp.Name(), j.Settings)
	default:
		return fmt.Errorf("unsupported OS print: %s", runtime.GOOS)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		return &PrintError{Printer: j.Settings.PrinterName, Err: err, Output: strings.TrimSpace(string(out))}
	}
	return nil
}

// PrintError is returned when the OS print command fails (bad printer name, offline, no driver).
// It keeps the command output so the UI can say more than "exit status 1".
type PrintError struct {
	Printer string
	Err     error
	Output  string
}

func (e *PrintError) Error() string {
	if e.Output != "" {
		return fmt.Sprintf("printer %q: %s (%v)", e.Printer, e.Output, e.Err)
	}
	return fmt.Sprintf("printer %q: %v", e.Printer, e.Err)
}

func (e *PrintError) Unwrap() error { return e.Err }

func writeSerial(j *Job) error {
	portName := j.Settings.ComPort
	if portName == "" {
		return fmt.Errorf("COM port nije izabran")
	}
	mode := &serial.Mode{BaudRate: 9600, DataBits: 8, Parity: serial.NoParity, StopBits: serial.OneStopBit}
	port, err := serial.Open(portName, mode)
	if err != nil {
		return err
	}
	defer port.Close()

	content := j.Rendered()
	enc := charmap.CodePage852
	if j.Settings.SerialType == "Secunda" {
		encoded, err := enc.NewEncoder().Bytes([]byte(content))
		if err != nil {
			encoded = []byte(content)
		}
		lines := strings.Split(string(encoded), "\n")
		for _, line := range lines {
			payload := append([]byte{26, 0, 255}, []byte(line)...)
			if _, err := port.Write(payload); err != nil {
				return err
			}
		}
		_, err = port.Write([]byte{26, 1, 255})
		return err
	}
	_, err = port.Write([]byte(content))
	return err
}

var fiscalCounter struct {
	sync.Mutex
	n int
}

func nextFiscalID() int {
	fiscalCounter.Lock()
	defer fiscalCounter.Unlock()
	fiscalCounter.n++
	if fiscalCounter.n > 99 {
		fiscalCounter.n = 1
	}
	return fiscalCounter.n
}

func writeFiscal(j *Job) error {
	folder := j.Settings.PrinterFolder
	if folder == "" {
		return fmt.Errorf("folder štampača je prazan")
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	content := j.Rendered()
	typ := strings.ToLower(j.Settings.FiscalType)
	body, name, encName := fiscalPayload(typ, content, j.Settings, nextFiscalID())
	enc := encodingFor(encName)
	encoded, err := enc.NewEncoder().Bytes([]byte(body))
	if err != nil {
		encoded = []byte(body)
	}
	return os.WriteFile(filepath.Join(folder, name), encoded, 0o644)
}

func fiscalPayload(typ, content string, s Settings, id int) (body, filename, encoding string) {
	ext := s.FileExt
	if ext == "" {
		ext = "inp"
	}
	switch typ {
	case "elink":
		var b strings.Builder
		b.WriteString("L,1,______,_,__;\n")
		for _, line := range strings.Split(content, "\n") {
			fmt.Fprintf(&b, "I,1,______,_,__;%s;\n", line)
		}
		b.WriteString("H,1,______,_,__;\n")
		return b.String(), fmt.Sprintf("snd.%d%d.%s", time.Now().UnixMilli(), id, ext), "cp1250"
	case "tring":
		xml := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
   <Zahtjev xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
     <BrojZahtjeva>%d</BrojZahtjeva>
     <VrstaZahtjeva>6</VrstaZahtjeva>
     <Parametri>
        <Parametar>
           <Naziv>Text</Naziv>
           <Vrijednost>%s</Vrijednost>
        </Parametar>
     </Parametri>
  </Zahtjev>
`, id, xmlEscape(content))
		return xml, fmt.Sprintf("snd.%d.xml", id), "UTF-8"
	case "tringt202":
		var b strings.Builder
		b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
         <USER_TEXT>
`)
		for _, line := range strings.Split(content, "\n") {
			fmt.Fprintf(&b, `            <DATA TXT="%s"/>`+"\n", xmlEscape(line))
		}
		b.WriteString("         </USER_TEXT>\n")
		return b.String(), fmt.Sprintf("snd.%d.xml", id), "UTF-8"
	case "tremol":
		xml := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8" ?>
<TremolFpServer Command="NonFiscal">
  <Print>%s</Print>
</TremolFpServer>        
`, xmlEscape(content))
		if ext == "inp" {
			ext = "xml"
		}
		return xml, fmt.Sprintf("snd.%d.%s", id, ext), "UTF-8"
	case "fp&tm", "fptm":
		var b strings.Builder
		b.WriteString("38,1,______,_,__;\r\n")
		for _, line := range strings.Split(content, "\n") {
			fmt.Fprintf(&b, "42,1,______,_,__;%s;\r\n", line)
		}
		b.WriteString("39,1,______,_,__;\r\n")
		return b.String(), fmt.Sprintf("snd.%d%d.%s", time.Now().UnixMilli(), id, ext), "cp1250"
	case "mep1000":
		var b strings.Builder
		b.WriteByte('{')
		for i, line := range strings.Split(content, "\n") {
			if i > 0 {
				b.WriteByte('\n')
			}
			fmt.Fprintf(&b, "P,1,______,_,__;%s;", line)
		}
		b.WriteString("}\n")
		return b.String(), fmt.Sprintf("snd.%d%d.%s", time.Now().UnixMilli(), id, ext), "cp1250"
	default:
		return content, fmt.Sprintf("snd.%d.txt", id), "UTF-8"
	}
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

func encodingFor(name string) encoding.Encoding {
	switch strings.ToLower(name) {
	case "cp1250":
		return charmap.Windows1250
	case "cp852":
		return charmap.CodePage852
	default:
		return unicode.UTF8
	}
}

// ListPrinters returns the printers the OS knows about: installed local printers and
// network printers connected to this machine. It returns nil when none can be listed.
func ListPrinters() []string {
	switch runtime.GOOS {
	case "windows":
		// One script that gathers every place Windows keeps printers, because no single source
		// has them all: Get-Printer (local queues and, usually, connections), Win32_Printer (what
		// the old Printers control panel shows) and the per-user connection list in the registry
		// (\\server\queue printers added with "Connect to printer").
		if out, err := run("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", windowsPrinterScript); err == nil {
			if names := parsePrinterLines(out); len(names) > 0 {
				return names
			}
		}
		if out, err := run("wmic", "printer", "get", "name"); err == nil {
			return parsePrinterLines(strings.Replace(out, "Name", "", 1))
		}
	case "darwin", "linux":
		// -e lists every destination, including network and driverless ones, one name per line
		if out, err := run("lpstat", "-e"); err == nil {
			if names := parsePrinterLines(out); len(names) > 0 {
				return names
			}
		}
		if out, err := run("lpstat", "-a"); err == nil {
			return parseLpstatAccepting(out)
		}
	}
	return nil
}

// windowsPrinterScript prints one printer name per line. Each source is tried on its own so a
// failure in one (no spooler cmdlets, no CIM, no registry key) does not hide the others.
const windowsPrinterScript = `[Console]::OutputEncoding=[System.Text.Encoding]::UTF8
$n=@()
try { $n += Get-Printer -ErrorAction Stop | ForEach-Object { $_.Name } } catch {}
try { $n += Get-CimInstance -ClassName Win32_Printer -ErrorAction Stop | ForEach-Object { $_.Name } } catch {}
try {
  Get-ChildItem 'HKCU:\Printers\Connections' -ErrorAction Stop | ForEach-Object {
    $k = $_.PSChildName
    if ($k.StartsWith(',,')) { $k = $k.Substring(2); $i = $k.IndexOf(','); if ($i -gt 0) { $n += ('\\' + $k.Substring(0,$i) + '\' + $k.Substring($i+1)) } }
  }
} catch {}
$n | Sort-Object -Unique`

func run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	hideWindow(cmd)
	out, err := cmd.Output()
	return string(out), err
}

// parsePrinterLines reads one printer name per line (names may contain spaces), dropping
// blanks and duplicates and sorting the result.
func parsePrinterLines(out string) []string {
	seen := map[string]bool{}
	var names []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		// Windows printer names are case-insensitive: the same queue can come from two sources
		if key := strings.ToLower(line); line == "" || seen[key] {
			continue
		} else {
			seen[key] = true
		}
		names = append(names, line)
	}
	sort.Strings(names)
	return names
}

// parseLpstatAccepting reads `lpstat -a` ("name accepting requests since ...").
func parseLpstatAccepting(out string) []string {
	var lines []string
	for _, line := range strings.Split(out, "\n") {
		if fields := strings.Fields(line); len(fields) > 0 {
			lines = append(lines, fields[0])
		}
	}
	return parsePrinterLines(strings.Join(lines, "\n"))
}
