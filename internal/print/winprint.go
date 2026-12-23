package print

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Windows OS printing goes through System.Drawing (GDI) instead of `notepad /pt`:
//   - Notepad ignores the page width, scale and margin settings and uses its own font;
//   - the new Windows 11 Notepad returns at once, so the temp file was deleted before it was read;
//   - Notepad exits 0 even when the printer is unknown or offline, so errors were silent.
//
// The script reads the receipt as UTF-8 (diacritics survive), prints it in a fixed-width font and
// only returns once the job is queued, so the caller can safely delete the file afterwards.
// It is ASCII only on purpose: PowerShell 5 reads a script without BOM as ANSI.
const windowsPrintScript = `param(
  [string]$Printer,
  [string]$Path,
  [double]$WidthMm = 80,
  [double]$Scale = 0.8,
  [double]$LeftMm = 0,
  [double]$TopMm = 0,
  [double]$Factor = 1
)
$ErrorActionPreference = 'Stop'
try {
  Add-Type -AssemblyName System.Drawing
  $text = [System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)
  $script:lines = @($text.Replace("` + "`r" + `", '') -split "` + "`n" + `")
  while ($script:lines.Count -gt 1 -and $script:lines[$script:lines.Count - 1] -eq '') {
    $script:lines = @($script:lines[0..($script:lines.Count - 2)])
  }
  $script:next = 0
  $script:maxLen = 1
  foreach ($l in $script:lines) { if ($l.Length -gt $script:maxLen) { $script:maxLen = $l.Length } }

  $pd = New-Object System.Drawing.Printing.PrintDocument
  $pd.PrinterSettings.PrinterName = $Printer
  if (-not $pd.PrinterSettings.IsValid) { throw "printer not found: $Printer" }
  $pd.DocumentName = 'Vanguard'
  $pd.OriginAtMargins = $false
  $pd.DefaultPageSettings.Margins = New-Object System.Drawing.Printing.Margins(0, 0, 0, 0)

  $script:Scale = $Scale
  $script:Factor = $Factor
  $script:WidthMm = $WidthMm
  $script:LeftMm = $LeftMm
  $script:TopMm = $TopMm

  $pd.add_PrintPage({
    param($sender, $e)
    $g = $e.Graphics
    $g.PageUnit = [System.Drawing.GraphicsUnit]::Millimeter
    $fmt = [System.Drawing.StringFormat]::GenericTypographic
    $fmt.FormatFlags = $fmt.FormatFlags -bor [System.Drawing.StringFormatFlags]::MeasureTrailingSpaces
    # text block width: the configured page width, but never wider than the sheet minus the left margin
    $pageW = $e.PageSettings.PrintableArea.Width * 25.4 / 100
    $avail = $script:WidthMm
    if ($pageW -gt 0 -and ($pageW - $script:LeftMm) -lt $avail) { $avail = $pageW - $script:LeftMm }
    # pick the font size so the longest line fills the block, then apply the page scale and the font size factor
    $ref = New-Object System.Drawing.Font('Courier New', 10, [System.Drawing.FontStyle]::Regular, [System.Drawing.GraphicsUnit]::Point)
    $probe = 'M' * 40
    $charW = $g.MeasureString($probe, $ref, 100000, $fmt).Width / 40
    $ref.Dispose()
    $size = 10 * ($avail / ($script:maxLen * $charW)) * $script:Scale * $script:Factor
    if ($size -gt 14) { $size = 14 }
    if ($size -lt 4) { $size = 4 }
    $font = New-Object System.Drawing.Font('Courier New', $size, [System.Drawing.FontStyle]::Regular, [System.Drawing.GraphicsUnit]::Point)
    $lineH = $font.GetHeight($g)
    $y = $script:TopMm
    $limit = $e.PageSettings.PrintableArea.Height * 25.4 / 100
    while ($script:next -lt $script:lines.Count) {
      if ($limit -gt 0 -and ($y + $lineH) -gt $limit -and $y -gt $script:TopMm) { break }
      $g.DrawString($script:lines[$script:next], $font, [System.Drawing.Brushes]::Black, $script:LeftMm, $y, $fmt)
      $y += $lineH
      $script:next++
    }
    $font.Dispose()
    $e.HasMorePages = ($script:next -lt $script:lines.Count)
  })
  $pd.Print()
  exit 0
} catch {
  [Console]::Error.WriteLine($_.Exception.Message)
  exit 1
}
`

// windowsPrintArgs builds the powershell command line for one print job.
func windowsPrintArgs(script, file string, s Settings) []string {
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	width := float64(s.PageWidth)
	if width <= 0 {
		width = 80
	}
	scale := s.PageScale
	if scale <= 0 || scale > 1.5 {
		scale = 0.8
	}
	// Large is done by shortening the rendered lines (the font is fitted to the longest line),
	// so only Small needs the explicit factor here.
	factor := min(fontFactor(s.FontSize), 1)
	return []string{
		"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", script,
		"-Printer", s.PrinterName, "-Path", file,
		"-WidthMm", f(width), "-Scale", f(scale),
		"-LeftMm", f(float64(s.LeftMargin)), "-TopMm", f(float64(s.TopMargin)),
		"-Factor", f(factor),
	}
}

// printWindows runs the GDI print script and waits for it. The receipt file must outlive the call.
func printWindows(file string, s Settings) error {
	script, err := os.CreateTemp("", "vanguard-print-*.ps1")
	if err != nil {
		return err
	}
	defer os.Remove(script.Name())
	if _, err := script.WriteString(windowsPrintScript); err != nil {
		script.Close()
		return err
	}
	script.Close()
	cmd := exec.Command("powershell", windowsPrintArgs(script.Name(), file, s)...)
	hideWindow(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return &PrintError{Printer: s.PrinterName, Err: err, Output: strings.TrimSpace(string(out))}
	}
	return nil
}
