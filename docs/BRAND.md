# gh-tui Brand

## Essence

**Know what needs you. Spot what went quiet.**

Silence is the alert. A run that did not happen matters as much as one that
failed. The voice is calm, direct, and precise: a colleague on call, not a
salesperson.

The project is independent. Do not use the Octocat or GitHub logo, or imply an
affiliation.

## Logo

`assets/logo.svg` is the approved icon. `assets/favicon.svg`,
`site/logo.svg`, and `site/favicon.svg` use the same SVG exactly.

- ViewBox: `0 0 64 64`; the background is part of the mark.
- Minimum rendered size: `16px`.
- Keep clear space equal to one quarter of the icon width on every side.
- Do not distort, rotate, recolor, shade, or separate the cat shape from its
  background.

## Lockup

Use the icon beside the lowercase name `gh-tui` in JetBrains Mono Bold, with a
`12px` gap. The site header icon is `32px`. In the TUI, use `>_ gh-tui`.

## Typography

| Use | Typeface | Weight |
|---|---|---:|
| Headings | Bricolage Grotesque | 700 |
| Body copy | Bricolage Grotesque | 400 |
| Code, terminal, and brand name | JetBrains Mono | 700 for the name |

## Colors

| Context | Meaning | Hex |
|---|---|---|
| Page | Background | `#EEF1F4` |
| Page | Text | `#14213D` |
| Page | Secondary | `#4A566E` |
| Page | Highlight | `#0F766E` |
| Page | Failure | `#C2362B` |
| Terminal | Background | `#0B1020` |
| Terminal | Text | `#E6EAF2` |
| Terminal | Secondary | `#8A94A8` |
| Terminal | Highlight | `#2DD4BF` |
| Terminal | Warning | `#F0C674` |
| Terminal | Failure | `#F87171` |
| Terminal | Success | `#86EFAC` |
| Light terminal | Highlight | `#0F766E` |
| Light terminal | Warning | `#8A5A00` |
| Light terminal | Failure | `#C2362B` |
| Light terminal | Success | `#166534` |
| Light terminal | Secondary | `#4A566E` |

In the TUI, use the terminal's default text color and background. Do not paint
the background or force the primary text color. Pair every semantic color with
a symbol or text label; color is never the only signal. Support 16-color
terminals and `NO_COLOR`.

## Contrast

Ratios use the WCAG relative-luminance formula, rounded to two decimals. Light
terminal ratios use white (`#FFFFFF`) as the example terminal background.
Text combinations meet the 4.5:1 AA threshold; logo strokes are non-text
graphics and exceed 3:1.

| Foreground | Background | Use | Contrast |
|---|---|---|---:|
| `#14213D` | `#EEF1F4` | Page text | 14.09:1 |
| `#4A566E` | `#EEF1F4` | Page secondary | 6.51:1 |
| `#0F766E` | `#EEF1F4` | Page highlight | 4.83:1 |
| `#C2362B` | `#EEF1F4` | Page failure | 4.80:1 |
| `#E6EAF2` | `#0B1020` | Terminal text | 15.70:1 |
| `#8A94A8` | `#0B1020` | Terminal secondary | 6.20:1 |
| `#2DD4BF` | `#0B1020` | Terminal highlight | 10.17:1 |
| `#F0C674` | `#0B1020` | Terminal warning | 11.75:1 |
| `#F87171` | `#0B1020` | Terminal failure | 6.84:1 |
| `#86EFAC` | `#0B1020` | Terminal success | 13.48:1 |
| `#0F766E` | `#FFFFFF` | Light terminal highlight | 5.47:1 |
| `#8A5A00` | `#FFFFFF` | Light terminal warning | 5.93:1 |
| `#C2362B` | `#FFFFFF` | Light terminal failure | 5.45:1 |
| `#166534` | `#FFFFFF` | Light terminal success | 7.13:1 |
| `#4A566E` | `#FFFFFF` | Light terminal secondary | 7.38:1 |
| `#E6EAF2` | `#14213D` | Logo cat | 13.25:1 |
| `#14213D` | `#E6EAF2` | Logo terminal chevron | 13.25:1 |
| `#0F766E` | `#E6EAF2` | Logo terminal stroke | 4.54:1 |

## Queue symbols

| Meaning | Symbol |
|---|---|
| Waiting for you | `●` |
| Ready | `✓` |
| Blocked | `✗` |
| Assigned | `○` |
| Quietly stalled | `▯` |
| Selected row | `▌` |
| Wide-screen divider | `│` |

## Voice examples

**Do:** “Run missing for 3d. View workflow.”

**Do not:** “Powerful insights keep you in your flow!”
