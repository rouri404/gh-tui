# gh-tui

## Commands

- `just check`
- `go run ./cmd/gh-tui`
- `go run ./cmd/gh-tui --demo`
- `go build -o gh-tui ./cmd/gh-tui`

## Scope

Live mode reads the signed-in user's queue with `gh api graphql`. The only
writes are approving and merging a pull request, each after the user types its
number, and posting a comment the user typed (`internal/github/write.go`). Never handle the token or add telemetry.
Tests must never write to GitHub. `--demo`
stays offline, with invented data defined in `internal/demo`.

## Structure

- `cmd/gh-tui`: command entry point and `--demo` flag.
- `internal/demo`: fictional queue fixture data.
- `internal/github`: live queue, approve and merge through the GitHub CLI.
- `internal/domain`: queue item types.
- `internal/ui`: Bubble Tea model, navigation and rendering.
- `site`: static landing page.

The UI is deterministic for fixed data and dimensions. Use Bubble Tea v2:
`tea.View`, `tea.KeyPressMsg`, and `charm.land/...` import paths.
