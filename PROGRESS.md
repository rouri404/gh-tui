# Progress

## Current deliverable

Offline queue demo

## Done

- One queue screen with invented PR, issue, and workflow examples.
- Keyboard navigation, selection preview, filtering and contextual help.
- Four golden screen sizes: 60x15, 80x24, 120x40 and 200x60.
- Responsive, static landing page with a deployment workflow; no remote publish.
- English and Brazilian Portuguese READMEs and MIT license.

## Scope

The deliverable is only the offline demo. It has no authentication, credentials,
API client, cache, writes, or network requests.

## Verification

Run `just check` for race tests and `go vet`. The Pages workflow deploys only
after the repository is pushed and Pages is enabled; neither action is performed
from this checkout.
