# qr

QR code PNG generator. Text from an argument, a file, or stdin.

```
qr "https://example.com" -o out.png
qr -f message.txt -o out.png
echo "hello" | qr -o out.png
```

- `-o, --output` (required): destination PNG. Missing parent directories are created.
- `--force`: overwrite an existing output file.
- An explicit text argument or `--file` takes precedence; stdin is read only when neither is given.

## Install

```
go install github.com/marklap/qr@latest
```

## Build

`make test` runs the tests. `make build` cross-compiles linux, darwin, and windows (amd64 and arm64) into `dist/`, named `qr-<version>-<os>-<arch>`. `VERSION` defaults to the short commit SHA; override with `make build VERSION=x`.

## Release

Every push to `main` runs tests, builds all binaries, and publishes a GitHub release tagged with the short SHA. The workflow fails if that version already exists. Run it manually from the Actions tab (`workflow_dispatch`) with an optional `version` input to override the SHA.
