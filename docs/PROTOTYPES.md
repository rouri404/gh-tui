# Phase 0 Visual Directions

The prototypes use realistic fixture data and fixed 120x40 dimensions.

## Direction A: calm ledger

One-line rows, a heavy left gutter, strong reason text and a quiet right preview.
Groups are separated by weight rather than boxes.

- Palette: background `#0B1020`, selected `#2DD4BF`, wait `#F0C674`,
  failure `#F87171`, success `#86EFAC`.
- Selection: filled cyan 2px-equivalent marker and bold title.
- Groups: uppercase headings with generous whitespace.

## Direction B: alert-first rail

The queue keeps one narrow status rail at the left. Failures and waiting reasons
appear before repository titles, making interruption more visible.

- Palette: background `#111827`, failure `#FB7185`, wait `#FBBF24`,
  success `#34D399`, selected `#60A5FA`.
- Selection: blue row highlight plus a solid bar.
- Groups: compact red/amber heading rules.

## Direction C: editorial split

The queue is one restrained typographic column. The preview is larger and acts
like an issue memo, with metadata aligned at the right.

- Palette: background `#161616`, text `#E7E5E4`, success `#A7F3D0`,
  failure `#FDA4AF`, wait `#FDE68A`, selected `#38BDF8`.
- Selection: selected title and left indent, no full-row block.
- Groups: section numbering and large title spacing.

## Selected direction

**Direction A: calm ledger** is selected for implementation. It gives queue
priority, reason text and preview hierarchy more room than the alert-heavy
alternative while remaining readable in 16-color terminals.
