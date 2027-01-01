# Design decisions

## Mobile terminal width

At 360px, sixty JetBrains Mono columns at the 14px terminal font size are wider
than the available page content. Keep the exact 60x15 golden and its vertical
text size, use horizontal-only CSS scaling as needed through 768px, and show
the 60x15 sample at mobile widths. Do not wrap, crop, or add horizontal
scrolling. Firefox review at 360px is required to verify the result remains
legible.

## Local fonts

Bundle the variable font files and their SIL Open Font License 1.1 texts from
the official Google Fonts repository under `site/fonts/`. Use relative paths
and no font CDN so the page remains self-contained.

## Schedule example

The timeline shows illustrative sample data only. Keep “Sample data” and
“Planned: silent schedule detection” visible; do not imply that the demo detects
missed schedules or reads a live queue.
