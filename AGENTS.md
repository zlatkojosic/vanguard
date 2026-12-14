# Vanguard — agent contract

NTS POS desktop client.
Go owns protocol, operators, print, hardware, and self-update; HTML/CSS/JS in `frontend/dist/` is the Wails UI shell.
Operational detail lives in [`README.md`](README.md) — do not duplicate long runbooks here.

## Architecture

- **Entry:** `main.go`, `app.go` — Wails app wiring and POS session bootstrap.
- **UI bridge:** `internal/pos` — screens, navigation, session state, upgrade prompts.
- **Backend protocol:** `internal/netproto` (socket), `internal/fulgor` (REST to Fulgor/xrecharge).
- **Business flows:** `internal/operators` — per-service handlers (sale, xbon, lampica, aircache, …).
- **Cross-cutting:** `internal/store` (prefs JSON), `internal/i18n`, `internal/print`, `internal/card`, `internal/crypt`, `internal/hardware`, `internal/services`, `internal/upgrade`.
- **Frontend:** static assets in `frontend/dist/`; Wails bindings land in `frontend/wailsjs/` (generated, gitignored).
- **Build metadata:** `wails.json` — product name/version and post-build SHA256 hook.

Transport is always REST over HTTPS to Fulgor, using `server` and `port` from prefs or `app.properties`.

## Package map

| Area | Path |
|------|------|
| POS session and screens | `internal/pos/` |
| Fulgor REST client | `internal/fulgor/` |
| Socket codec | `internal/netproto/` |
| Operator handlers | `internal/operators/` |
| Receipt print/render | `internal/print/` |
| Self-update (FTP download, apply) | `internal/upgrade/` |
| Preferences persistence | `internal/store/` |
| Static UI | `frontend/dist/` |
| SHA256 sidecar generator | `scripts/writesha.go` |

## Configuration

- **Runtime defaults:** copy `app.properties.example` → `app.properties` in the working directory.
- **User prefs:** OS config dir, file `vanguard/prefs.json` (language `bs` / `sr` / `sr-cyrl` / `sr-ekav` / `sr-cyrl-ekav` / `hr` / `en`, limited by Fulgor's `languages` list, server, FTP host/port, …).
- **FTP upgrade host:** prefs keys `storeIp` and `storePort` (Settings → Application).
- **Dev skip self-update:** env `VANGUARD_SKIP_UPGRADE=1`.

## Dev workflow

Always run Go commands from the repo root (`nts/vanguard` module).

```bash
go test ./internal/...
wails dev
```

Quick compile check without the Wails watcher:

```bash
go test ./internal/...
wails build
```

CI (`.gitlab-ci.yml`) runs only `go test ./internal/...`.

## Build and release

- **Wails CLI:** v2.9.2 — `go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.2`
- **Go:** 1.21+ (1.23.3+ on macOS 15 per README)
- **macOS / native:** `wails build` → `build/bin/vanguard` (or `.app` bundle)
- **Windows exe:** `wails build -platform windows/amd64` → `build/bin/NPOS.exe`
- **Checksum:** post-build hook writes `NPOS.exe.sha256` next to the binary via `scripts/writesha.go`
- **Gitignored outputs:** `build/bin/`, `*.exe`, `frontend/wailsjs/`, `out/`

GitHub releases live at `https://github.com/zlatkojosic/vanguard/releases`.

## Self-update contract

When the backend reports a newer `appVer`, Vanguard downloads over FTP:

```text
ftp://{storeIp}:{storePort}/vanguard/versions/version{appVer}/
```

Credentials are fixed in `internal/upgrade/upgrade.go` (`application` / `123app!`).
Expected artifacts include `NPOS.exe` (+ `.sha256`) and optionally `vanguard.exe` (+ `.sha256`).
Staging directory: `{exe-dir}/newVersion/`.

Do not change the remote path or credential scheme without coordinating FTP server layout and deployed terminals.

## Editing guidelines

- Prefer extending `internal/operators` for new service flows rather than duplicating protocol logic in `internal/pos`.
- Keep i18n strings in `internal/i18n/lang_*.properties`; avoid hard-coded UI copy in Go or JS. `lang_bs` is the reference and fallback pack. Every key in `lang_sr` / `lang_sr_ekav` needs a Cyrillic twin in `lang_sr_cyrl` / `lang_sr_cyrl_ekav`, except `print.*` (tests enforce it). Fixed wording on paper is a `print.Label` (a `print.*` key), rendered by `Session.P` (always Latin).
- Match existing test style: table-driven tests colocated as `*_test.go` under each package.
- After changing upgrade, print, or protocol code, run `go test ./internal/...` before proposing a build.
- Do not commit generated Wails bindings, local logs, `out/`, or built binaries.

## Authority map

| Topic | Read |
|-------|------|
| Run, package, keyboard/window notes | [`README.md`](README.md) |
| Wails app name, output binary, version | [`wails.json`](wails.json) |
| Example server/printer config | [`app.properties.example`](app.properties.example) |
| FTP upgrade implementation | `internal/upgrade/upgrade.go`, `internal/upgrade/ftp.go`, `internal/upgrade/apply.go` |
| Settings form fields (incl. FTP) | `internal/pos/screens.go` (`uiSystem`) |
| Fulgor REST integration | `internal/fulgor/client.go` |
