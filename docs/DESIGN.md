# gh-tui Visual Design

## Selected direction

The Phase 0 direction is **calm ledger**: typographic hierarchy, one quiet
selection marker and no decorative panel borders.

## Queue hierarchy

Groups are separated by uppercase headings and vertical spacing. The active item
uses a filled or text marker and bold title. The reason line is shown below the
title and uses failure/warning/success colors only with text.

## Palette

| Use | Hex |
|---|---|
| Background | `#0B1020` |
| Selection | `#2DD4BF` |
| Warning | `#F0C674` |
| Failure | `#F87171` |
| Success | `#86EFAC` |

The palette is an enhancement, not the meaning itself. Every color state has
text or an explicit symbol. At 16 colors, styles fall back to the terminal's
named colors.

## Layout

- 120 columns or wider: queue and preview side by side.
- 60 to 119 columns: single queue column; Enter opens the detail view.
- Below 60 columns by 15 rows: short "terminal too small" screen.

The layout preserves selection and scroll position across resize. It uses
terminal cell width, not byte length, for alignment.
