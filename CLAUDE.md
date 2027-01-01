# gh-tui

## Commands

- `just check`
- `go run ./cmd/gh-tui`
- `go run ./cmd/gh-tui --demo`
- `go build -o gh-tui ./cmd/gh-tui`

## Scope

Live mode reads the signed-in user's queue with `gh api graphql`. It is
read-only: no writes or mutations, no token handling, no telemetry. `--demo`
stays offline, with invented data defined in `internal/demo`.

## Structure

- `cmd/gh-tui`: command entry point and `--demo` flag.
- `internal/demo`: fictional queue fixture data.
- `internal/github`: read-only live queue through the GitHub CLI.
- `internal/domain`: queue item types.
- `internal/ui`: Bubble Tea model, navigation and rendering.
- `site`: static landing page.

The UI is deterministic for fixed data and dimensions. Use Bubble Tea v2:
`tea.View`, `tea.KeyPressMsg`, and `charm.land/...` import paths.
