<!-- Verified 2026-12-25 against dcce981. -->

# cloudlens

Terminal UI (k9s-style) for browsing AWS and GCP resources. Go (`go.mod`: go 1.25.0), cobra CLI, `derailed/tview` + `tcell` for the TUI, aws-sdk-go-v2 and Google Cloud Go clients. Fork of `one2nc/cloudlens`; module path stays `github.com/one2nc/cloudlens`. Planning output, if any, goes to `_bmad-output/`.

## Policy

- Keep the Go module path `github.com/one2nc/cloudlens`; the Makefile `-ldflags -X` version stamping depends on it.
- Never commit real AWS/GCP credentials, profiles or account IDs; tests and e2e run against `/dev/null` config files and LocalStack.
- `*.json` is gitignored repo-wide; `git add -f` a JSON file only when it is meant to be tracked.

## Where things are

- Submitting branches or PRs: follow `CONTRIBUTING.md` and `.github/pull_request-template.md`.
- Running unit tests, the LocalStack e2e smoke test, or driving the TUI by hand: follow `CONTRIBUTING.md` ("Testing Changes Locally").
- CLI entry and flags (`aws`, `gcp`, `--localstack`, `-r`, `--port`): `cmd/`.
- Cloud API calls: `internal/aws/` and `internal/gcp/`. Data access objects per resource: `internal/dao/`. Row/column rendering: `internal/render/`. Screens and per-view key actions: `internal/view/`. Shared widgets, key constants, prompt, app shell: `internal/ui/`. Table model, `:` command buffer, describe model: `internal/model/`.
- Adding or renaming a resource view touches all of: constant in `internal/constants.go`, alias in `internal/config/alias.go`, DAO + renderer in `internal/model/registry.go`, viewer in `internal/view/registrar.go`, plus the matching `dao/`, `render/`, `view/` files. Missing one is not a compile error: no alias gives "command not found", no viewer silently falls back to the generic browser, and no registry entry leaves a nil DAO/renderer.
- E2E driver: `scripts/e2e/tui.sh` (no args prints usage); fixtures in `scripts/e2e/seed.sh`; assertions in `scripts/e2e/smoke.sh`.

## Running and verifying

- Unit tests: `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test ./...`. Plain `go test ./...` (what CI runs) can pick up your real AWS profiles and behave differently locally.
- Lint: CI runs `golangci-lint` (latest, default config, `only-new-issues`); there is no repo `.golangci.yml`, so run `golangci-lint run ./...` with defaults.
- Build: `make build` writes `execs/cloudlens`. Before claiming a TUI change works, run `make e2e-smoke` (needs LocalStack up via `make e2e-up`, plus Docker, AWS CLI v2, tmux and zip).
- To check a new key binding or screen by hand: `scripts/e2e/tui.sh start`, then `tui.sh keys`/`tui.sh type`/`tui.sh snap`; a crash or panic stays readable in `snap` after exit.
- cloudlens appends to `cloudlens.log` in its working directory; read it there when debugging a crash (the e2e harness runs from `.e2e/`).

## Conventions that differ from defaults

- New AWS code uses aws-sdk-go-v2; v1 (`github.com/aws/aws-sdk-go`) remains only in a few legacy spots. Do not add new v1 calls.
- Every AWS view must also work against LocalStack (`--localstack`); LocalStack is pinned to 3.8.1 in `docker-compose.yml` because later versions need an auth token.
- Logging uses `github.com/rs/zerolog/log`; never print to stdout/stderr from TUI code, as it corrupts the screen.

## Known pitfalls

- A checkout made with Windows git (e.g. under `/mnt/<drive>/` in WSL) has CRLF line endings: every file shows as modified and `scripts/e2e/*.sh` fail with `bash\r: No such file`. Fix with `git config core.autocrlf input` and a fresh checkout, not by committing CRLF.
- `.github/workflows/release.yml` sets up Go 1.19 while `go.mod` requires 1.25; release builds fail until it uses `go-version-file: go.mod`.
