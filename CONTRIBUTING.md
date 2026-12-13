# Contributing

## Development setup

Install Go 1.26 or newer, then run:

```bash
go mod download
go test ./...
```

## Live switch tests

Live tests require a local `.env` file with switch credentials. Never commit that file.

```bash
set -a
. ./.env
set +a
RTL930X_LIVE_TEST=1 go test ./internal/client -run TestSwitchListVLANsLive -v
```

## Pull requests

- Keep changes focused.
- Add tests for parsers and provider behavior.
- Run `gofmt` and `go test ./...` before submitting.
- Do not include credentials or generated release artifacts.
