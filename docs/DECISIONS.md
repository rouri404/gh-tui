# Design decisions

## Responsive terminal samples

Each terminal sample is generated from the real TUI renderer and checked against
it in `internal/ui/site_render_test.go`. Show 60x30 at up to 768px, 80x24 from
769px through 1079px, and 120x25 from 1080px. At up to 600px, use a 9px
JetBrains Mono font at its normal width and 16px page margins; do not scale
horizontally, crop text, or add horizontal scrolling.

## Local fonts

Bundle the variable font files and their SIL Open Font License 1.1 texts from
the official Google Fonts repository under `site/fonts/`. Use relative paths
and no font CDN so the page remains self-contained.

## Schedule example

The timeline shows illustrative sample data only. Keep “Sample data” and
“Planned: silent schedule detection” visible; do not imply that the demo detects
missed schedules or reads a live queue.
