# gh-tui Demo

## Commands

- `just check`
- `go run ./cmd/gh-tui --demo`
- `go build -o gh-tui ./cmd/gh-tui`

## Scope

This deliverable is an offline queue demo only. Keep all data invented and
defined in `internal/demo`. Do not add login, network access, credentials,
telemetry, or writes.

## Structure

- `cmd/gh-tui`: command entry point and `--demo` flag.
- `internal/demo`: fictional queue fixture data.
- `internal/domain`: queue item types.
- `internal/ui`: Bubble Tea model, navigation and rendering.
- `site`: static landing page.

The UI is deterministic for fixed data and dimensions. Use Bubble Tea v2:
`tea.View`, `tea.KeyPressMsg`, and `charm.land/...` import paths.
