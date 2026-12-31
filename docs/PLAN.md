# Phase 0 Plan

## Name collision

The repository name `rouri404/gh-tui` is not an extension name until published.
Before release, check the GitHub CLI extension registry and GitHub repository
availability. This is a release-blocking check, not a reason to rename now.

## Current findings

- Latest checked module versions:
  `bubbletea/v2 v2.4.2`, `bubbles/v2 v2.2.2`, `lipgloss/v2 v2.1.2`,
  `glamour v1.0.1`, `modernc/sqlite v1.64.0`, `go-gh/v2 v2.17.1`,
  `cobra v1.10.2`, `robfig/cron/v3 v3.0.1`.
- Bubble Tea v2 uses `charm.land/...`, `tea.View`, `KeyPressMsg`, and declarative
  view fields. The guide confirms the migration rules in the project prompt.
- GitHub REST currently recommends conditional requests, serial polling, a
  1-second pause between writes, and `retry-after`/`x-ratelimit-reset` handling.
- Notification REST responses explicitly support fine-grained PAT? The current
  docs say notifications require classic PAT and `notifications` or `repo` scope.
  This must be proven by a live read after login is available.
- GitHub Actions schedule docs confirm off-hour delays/discard risks, UTC default,
  public inactive repositories disabled after 60 days, and default-branch-only
  workflow files.

## Competitor check

The README review did not find a dedicated silent-schedule monitor in gh-dash,
ghui/phui, or gh-enhance. ghui/phui includes Actions run monitoring, rerun and
cancel controls, but no expected-versus-actual scheduled-run calculation.
This is provisional because source-code-level confirmation is still needed.

## Architecture risks

1. **Bubble Tea v2 rendering with 2,000 items:** keep `Update` O(1) or O(page),
   and cache rendered lines. A disposable benchmark will measure key latency.
2. **GitHub auth/keyring in Toolbx:** read-only login and host-browser handoff
   must be proven inside the `csharp` toolbox. No writes are planned for Phase 0.
3. **Notifications token scope:** live read plus `X-GitHub-SSO` behavior must be
   measured before deciding whether notifications are mandatory or optional.

## Phase 0 evidence

- A disposable Bubble Tea v2 prototype compiled and rendered in 120x40.
- Unit tests passed for all three visual directions and cursor movement.
- `BenchmarkUpdateTwoThousandItems`: 77.62 ns/op, 72 B/op and 2 allocs/op on
  AMD Ryzen 7 5700X; this is below the 16 ms target with ample margin.
- The test measures model update cost, not a full terminal repaint. Full render
  performance must be measured again in Phase 1.

## Data model

`QueueItem` is the only stable queue row:

- `ID` (stable GitHub object or notification ID)
- `Kind`, `Repository`, `Number`, `Title`
- `Reasons []Reason`
- `PrimaryReason`, `NextAction`
- `WaitingSince`, `UpdatedAt`, `Selected` state is UI-only
- `CacheState`, `Partial`, `Warning`

Rules snapshot:

- `Snapshot` contains users, PR summaries, issues, notifications, workflow runs,
  cron definitions and observations.
- `BuildQueue(snapshot, me, now)` is pure, deterministic and returns sorted rows.
- `Store` caches snapshots and pending mutations, not UI state.

## GraphQL queries

Phase 2 should use two layers:

1. **Queue discovery:** search queries for user review requests, team review
   requests, authored PRs and assigned issues. Each list request returns only
   summary fields, including `statusCheckRollup.state`.
2. **Detail:** PR conversation, review threads, files, checks and merge metadata
   only after opening an item.

GraphQL calls should cap pagination at 100 nodes and stop at 500,000 nodes.
Responses containing both `data` and `errors` remain partial and are cached with
a warning.

## Proposed implementation order

1. Initialize module and `csharp` toolbox toolchain.
2. Build only disposable Phase 0 queue prototypes.
3. Add a benchmark for 2,000 queue items.
4. Add unit/httptest primitives for login, notification and redirect risks.
5. Record the chosen visual direction and begin Phase 1.
