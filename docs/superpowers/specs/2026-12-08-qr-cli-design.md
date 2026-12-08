# qr CLI design

## Intent
Small Go CLI that turns text into a QR code PNG. Input from a string arg, a file, or stdin. Output path chosen by the user. Distributed as static binaries for linux, macOS, and windows.

## Goals
- `qr [text] -f FILE -o OUT [--force]`
- Exactly one input source: `text` arg, `--file`, or piped stdin (read only when neither is given and stdin is not a TTY). Zero or multiple sources is a clear error, non-zero exit.
- `-o/--output` required. Creates missing parent dirs. Refuses to overwrite unless `--force`.
- Cross-compile (CGO off) to linux, darwin, windows x amd64, arm64 into `dist/`.
- Module path `github.com/marklap/qr` (personal GitHub account).

## Non-goals
SVG output, color/size flags, error-correction flags, release automation (add later if wanted).

## Approaches considered
1. **Go + `skip2/go-qrcode` + Cobra (chosen):** simplest PNG path, pure Go, popular CLI framework.
2. Go + `yeqown/go-qrcode`: more features we do not need yet.
3. Go + `boombuler/barcode`: lower level, manual PNG encoding.
Python + uv + Typer was the original plan; dropped in favour of Go for single-binary cross-compilation.

## Structure
- `main.go` (entry), `cmd/` (Cobra wiring only), small functions for resolve-input / render-PNG / write-file with reader and writer injected. No `internal/`.
- `Makefile` target for the six GOOS/GOARCH builds.

## Testing
Stdlib `testing`. Unit tests (input resolution, rendering) in separate files from CLI tests, which run the Cobra command in-process and decode the PNG to verify content. Behavior only.

## Left to the builder
Exact function names, error message wording, test decoder library choice.
