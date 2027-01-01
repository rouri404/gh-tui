# Design decisions

## Responsive terminal samples

Each terminal sample is generated from the real TUI renderer and checked against
it in `internal/ui/site_render_test.go`. Show the 120x30 render from 1081px and
the 40-column render at 1080px and below, in 12px JetBrains Mono. Do not crop
text or add horizontal scrolling.

## Local fonts

Bundle the variable font files and their SIL Open Font License 1.1 texts from
the official Google Fonts repository under `site/fonts/`. Use relative paths
and no font CDN so the page remains self-contained.

## Sample data

The site shows illustrative data only. Keep “Sample data. Expected daily at
02:00 UTC. Detecting missed runs is planned, not built.” visible.
