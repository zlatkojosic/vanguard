# Vanguard

NTS POS client. Protocol, print, and operator flows are Go; the UI is HTML/CSS/JS in a [Wails](https://wails.io) desktop shell.

## Prerequisites

- [Go 1.21+](https://go.dev/dl/) (Go 1.23.3+ on macOS 15)
- Wails CLI v2.9.2

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.2
export PATH="$(go env GOPATH)/bin:$PATH"
```

## Run

```bash
go test ./internal/...
wails dev
```

Or without the watcher:

```bash
wails build
./build/bin/vanguard
```

Place `app.properties` in the working directory (`server`, `port`, `printerName`, …). Copy `app.properties.example` to start. Preferences are stored in the OS config dir as `vanguard/prefs.json` (including `language`). Languages are `bs` (default), `sr` and `sr-cyrl` (Serbian ijekavian, Latin and Cyrillic), `sr-ekav` and `sr-cyrl-ekav` (Serbian ekavian), `hr`, and `en`. The `languages` list in Fulgor's `operators.json` limits which of them the POS offers, first one as default; printed tickets follow the selected language, with Cyrillic choices printing in Latin.

Vanguard always talks to Fulgor over HTTPS. Set the host in **Settings → Application** (or the same keys in `app.properties`):

```
server=127.0.0.1
port=9494
```

The Application screen has host and port (always HTTPS).

Window size is 480×560. Keyboard: Enter confirms, Escape goes back, digits 1–9 select menu tiles when shortcuts are enabled.

## Package

macOS / current OS:

```bash
wails build
```

Windows `.exe` (run on Windows, or from this Mac with Docker):

```bash
wails build -platform windows/amd64
```

The binary lands in `build/bin/`.
