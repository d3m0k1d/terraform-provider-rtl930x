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

## Release readiness

Before proposing a release:

1. Update `CHANGELOG.md` with user-visible changes and known limitations.
2. Run `go test -count=1 -race -tags=integration ./...`, `go vet ./...`, and `git diff --check`.
3. Build the provider and validate the Terraform schemas and documentation examples against the local development override.
4. Run `goreleaser check` when GoReleaser is available; verify the release signing secrets are configured in the GitHub repository before tagging.
5. Review the final diff and confirm no credentials, local state files, or test artifacts are tracked.

The release workflow publishes on a `v*` tag. Do not create a tag or publish a release as part of a pull request review.
