# gh-tui Design

## Principle

**Silence is the alert.** Regular runs form a rhythm; the missing run is an
empty, dashed slot. The selected visual direction is the calm ledger.

## Queue

- The header is `>_ gh-tui` with the total count aligned right. At 120 columns
  and wider, add waiting, blocked, and silent counts; narrower screens show
  only the total.
- Group order is waiting, ready, blocked, assigned, then quietly stalled.
- Each group header uses its fixed symbol, exact label, bold weight, semantic
  color, and a count computed from the queue data.
- Each item uses two lines: a bold title with right-aligned age, then its
  repository reference and status-colored reason.
- Keep one blank line between groups when the list fits. Remove those gaps when
  the list needs to scroll so more groups remain visible.
- The selected row uses `▌` in highlight color, a bold title and a subtle
  background (`#1A2440` dark, `#DCE3EA` light).
- `Next:` belongs to the preview, not the queue list. The preview shows typed
  pull request, issue, and workflow details.
- Age, metadata, dividers, and footer hints use the secondary color. The footer
  is pinned to the last terminal row.

## Widths

- Below `60x15`, show only a short minimum-size message.
- At 60 to 119 columns, render a single queue column; Enter opens the preview.
- At 120 columns and wider, the list is 70 columns and the preview takes the
  rest, separated by one `│` divider that runs down to the footer spacing.
- Use cell width for layout and clipping. The selected item must stay in the
  visible scroll window after movement or resize.
- No boxes or other borders.

## TUI colors

The only color definitions live in `internal/ui/theme.go`. See
[BRAND.md](BRAND.md) for the exact palette and meanings. Normal text inherits
the terminal color; only the selected row has a painted background. The display remains legible
with 16-color terminals and `NO_COLOR`.

## Site

The static page uses the typography, spacing, and color tokens specified in the
site brief. It presents fictional sample data, identifies planned behavior, and
does not imply live queue functionality.
