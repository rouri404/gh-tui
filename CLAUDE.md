# gh-tui Development Guide

## Commands

- `toolbox run -c csharp just check`
- `cd docs/prototypes && toolbox run -c csharp go test -race ./...`
- `cd docs/prototypes && toolbox run -c csharp go vet ./...`

## Architecture

Keep code in `internal/domain`, `internal/github`, `internal/store`,
`internal/sync`, `internal/diff`, `internal/sanitize` and `internal/ui`.

- `domain` is pure and takes the clock as input.
- `ui` never performs network I/O; it reads store state and sends commands to
  `sync`.
- Every I/O call returns through a Bubble Tea command.
- A response carries its request ID and cannot replace a newer screen state.
- Leaving a screen cancels that screen's pending requests.

## Bubble Tea v2

- Import `charm.land/bubbletea/v2`, `charm.land/bubbles/v2` and
  `charm.land/lipgloss/v2`.
- `View()` returns `tea.View`.
- Set alternate screen, mouse mode and title on `tea.View`.
- Use `tea.KeyPressMsg`; `"space"` is a key string.
- Use `tea.PasteMsg` for pasted text.
- Never place I/O directly in `Update`.

## Security

- Sanitize external text before rendering.
- Never pass GitHub values through a shell.
- Never log, cache or panic with authentication tokens.
- OSC 52 copying is the only clipboard mechanism intended for remote use.
