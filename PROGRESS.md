# Progress

## Current deliverable

Live queue with confirmed approve and merge through the GitHub CLI, plus an
offline demo

## Done

- One queue screen with invented PR, issue, and workflow examples.
- Keyboard navigation, selection preview, filtering and contextual help.
- Golden screen sizes: 60x15, 80x24, 120x30, 120x40 and 200x60.
- Responsive static landing page, published at
  https://rouri404.github.io/gh-tui/.
- English and Brazilian Portuguese READMEs and MIT license.

## Scope

Live mode runs one `gh api graphql` query and shows review requests, your ready
or blocked pull requests and assigned issues, up to 30 of each. It approves or
merges a pull request only after its number is typed, posts comments on
request, and never handles the token. Writes were tested only against a fake `gh`. There is no cache, refresh, or scheduled-run
detection yet. `--demo` makes no network requests.

## Verification

Run `just check` for formatting, race tests, and `go vet`. The Pages workflow
publishes `site/` after a push; the page itself only shows sample data.
