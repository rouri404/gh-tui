<div align="center">

<img src="assets/logo.svg" alt="gh-tui logo" width="128">

# gh-tui

A terminal queue for the GitHub work that is waiting on you.<br>
It uses the GitHub CLI, writes only after you confirm, and has an offline demo.

**[Website](https://rouri404.github.io/gh-tui/)** · [Quick start](#quick-start) · [Keys](#keys) · [Docs](#documentation) · [Português](README.pt-BR.md)

</div>

> [!NOTE]
> Built for the GitHub Copilot Day sweepstakes (December 2026) with GitHub Copilot Fusion. #CopilotFusionSweepstakes

<img src="assets/screenshot.png" alt="gh-tui showing the sample queue and a workflow that has not run" width="100%">

## How it works

1. Run `gh-tui`. It asks `gh` for review requests, your ready or blocked pull requests, and issues assigned to you.
2. Move through the queue or filter by repository, title, or reason.
3. Open an item to see its details and URL.

Approve, merge and comment are the only writes. Approve and merge are tied to the commit that was on screen, and merge uses the repository's default method for you.

Each list holds up to 30 results, the most recently updated first. Run `gh-tui --demo` for sample data without any network request. The "Quietly stalled" group exists only in the demo: detecting missed scheduled runs is planned.

## Keys

| Key | Action |
| --- | --- |
| `j` / `↓` | Move down in the queue |
| `k` / `↑` | Move up in the queue |
| `g` / `Home` | Select the first queue item |
| `G` / `End` | Select the last queue item |
| `Enter` | Open the selected item, or apply a filter |
| `o` | Open the selected item on GitHub in your browser (live queue) |
| `a` | Approve a pull request waiting for your review, after typing its number (live queue) |
| `m` | Merge a ready pull request, after typing its number (live queue) |
| `c` | Comment on a pull request or issue; `Enter` posts it (live queue) |
| `/` | Start a filter |
| Text / paste | Add text to the active filter |
| `Backspace` / `Ctrl+H` | Remove the last character from the filter |
| `Esc` | Clear or cancel a filter; return from the detail or help screen |
| `?` | Open contextual help, or return from help |
| `q` / `Ctrl+C` | Quit (`q` outside the filter; `Ctrl+C` at any time) |

## Quick start

Requires Go 1.26, a signed-in [GitHub CLI](https://cli.github.com) (`gh auth login`) and an interactive terminal at least 60 columns wide and 15 rows tall. The preview panel appears at 120 columns.

```bash
git clone https://github.com/rouri404/gh-tui.git
cd gh-tui
go build -o gh-tui ./cmd/gh-tui
./gh-tui          # your queue
./gh-tui --demo   # sample data, offline
```

## Documentation

- [Design](docs/DESIGN.md)
- [Brand](docs/BRAND.md)
- [Decisions](docs/DECISIONS.md)
- [Prototypes](docs/PROTOTYPES.md)

## License

The project is licensed under [MIT](LICENSE). Fonts in `site/fonts/` are
licensed under the SIL Open Font License; see the license files in that
directory. gh-tui is an independent project and is not affiliated with GitHub.
