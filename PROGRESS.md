# Progress

## Current deliverable

Offline queue demo

## Done

- One queue screen with invented PR, issue, and workflow examples.
- Keyboard navigation, selection preview, filtering and contextual help.
- Golden screen sizes: 60x15, 80x24, 120x30, 120x40 and 200x60.
- Responsive static landing page, published at
  https://rouri404.github.io/gh-tui/.
- English and Brazilian Portuguese READMEs and MIT license.

## Scope

The deliverable is only the offline demo. It has no authentication, credentials,
API client, cache, writes, or network requests.

## Verification

Run `just check` for formatting, race tests, and `go vet`. The Pages workflow
publishes `site/` after a push; it does not add live queue behavior.
