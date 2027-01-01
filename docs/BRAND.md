# gh-tui Brand

## Mark

The mark is four vertical rhythm slots:

- Three solid bars at `x=4, 20, 36`, `y=12`, `8x40`.
- One empty slot at `x=53`, `y=13`, `6x38`, with a `2`-unit dashed stroke.
- SVG viewport: `0 0 64 64`.
- Light mark: `#14213D`; dark mark: `#E6EAF2`.
- No backdrop, gradient, shadow, rounded corner, or external logo.

The empty fourth slot is the missing run: **silence is the alert**.

## Terminal wordmark

```text
▮▮▮▯ gh-tui
```

Use the three filled blocks and one empty block together. Do not substitute
other glyphs or add a badge around them.

## TUI semantic colors

| Meaning | Color |
|---|---|
| Highlight | `#2DD4BF` |
| Warning | `#F0C674` |
| Failure | `#F87171` |
| Success | `#86EFAC` |
| Secondary | `#8A94A8` |

Normal text uses the terminal default. Never set a TUI background color. Color
must accompany the specified text or symbol and must degrade to 16-color and
`NO_COLOR` terminals.

## Queue symbols

| Queue group | Symbol |
|---|---|
| WAITING FOR YOU | `●` |
| READY TO MERGE | `✓` |
| YOUR PRS BLOCKED | `✗` |
| ASSIGNED TO YOU | `○` |
| QUIETLY STALLED | `▯` |
| Selected row | `▌` |
| Wide-screen divider | `│` |
