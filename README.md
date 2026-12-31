# gh-tui

**One terminal view for everything waiting on you in GitHub.**

`gh-tui` is a fast terminal interface that combines pull-request reviews,
assigned issues, notifications and GitHub Actions. It explains why each item
needs attention and points to the next action, instead of making you open
multiple dashboards.

> Status: active development. Phase 0 research and disposable UI prototypes are
> complete. The first usable demo is being built in Phase 1.

## Why gh-tui

- **A single actionable queue:** your reviews, ready-to-merge PRs, blocked PRs,
  unanswered threads, assigned issues and important notifications.
- **Actions across all watched repositories:** failures rise to the top.
- **Silent cron detection:** compare scheduled workflow expectations with the
  runs GitHub actually observed.
- **Keyboard-first and mouse-accessible:** work without depending on the mouse.
- **Local and private:** SQLite is local, private repository data stays in a
  `0600` cache, and there is no telemetry.

## Planned entry points

```text
gh-tui
gh-tui queue --json
gh-tui cron --json
gh-tui doctor
gh-tui cache clear
```

The app will also accept a pull request, issue or run URL and open it directly.

## Development

This project targets Fedora Silverblue/Toolbx and does not install build tools
on the immutable host. Development currently uses the existing `csharp`
Toolbox:

```bash
toolbox run -c csharp just check
```

The development toolchain is Go 1.26 or newer. The product uses Bubble Tea v2,
Lip Gloss v2, SQLite, Go GH, Cobra and the standard library wherever possible.

## Research status

The Phase 0 prototype:

- compiles against Bubble Tea v2.4.2;
- renders the selected calm-ledger direction;
- includes 2,000 realistic queue rows;
- passes unit and race checks;
- measures a 77 ns/op model update at 2,000 rows.

Full repaint performance is not yet a final performance claim.

## Security and privacy

- No telemetry.
- No shell execution for GitHub values.
- OSC/CSI/control sequences from external text are sanitized.
- Tokens are never written to cache, logs or panic reports.
- Cache files use owner-only permissions.
- `--read-only` disables writes throughout the GitHub layer.
- `--no-cache` keeps session data out of disk.

## Documentation

- [Phase 0 plan](docs/PLAN.md)
- [Visual directions](docs/PROTOTYPES.md)
- [Project progress](PROGRESS.md)

## License

MIT. See [LICENSE](LICENSE).
