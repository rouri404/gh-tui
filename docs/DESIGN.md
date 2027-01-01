# gh-tui Design

## Principle

**Silence is the alert.** Regular runs form a rhythm; the missing run is an
empty, dashed slot. The selected visual direction is the calm ledger.

## Queue

- The header is `>_ gh-tui` with the sample item count aligned to the right.
- Group order is waiting, ready, blocked, assigned, then quietly stalled.
- Each group header uses its fixed symbol, exact label, bold weight, semantic
  color, and a count computed from the queue data.
- There is exactly one blank line between groups.
- The selected row uses `▌` in highlight color and a bold title, never a filled
  background.
- Repository references share a title column sized from the widest `repo #n`.
- Reasons occupy the next line in secondary color.
- The footer is pinned to the last terminal row.

## Widths

- Below `60x15`, show only a short minimum-size message.
- At 60 to 119 columns, render a single queue column; Enter opens the preview.
- At 120 columns and wider, reserve 40% for the preview and separate it with one
  `│` column aligned from the top to the footer.
- Use cell width for layout and clipping. The selected item must stay in the
  visible scroll window after movement or resize.
- No boxes or other borders.

## TUI colors

The only color definitions live in `internal/ui/theme.go`. See
[BRAND.md](BRAND.md) for the exact palette and meanings. Normal text inherits
the terminal color; no TUI background is painted. The display remains legible
with 16-color terminals and `NO_COLOR`.

## Site

The static page uses the typography, spacing, and color tokens specified in the
site brief. It presents fictional sample data, identifies planned behavior, and
does not imply live queue functionality.
