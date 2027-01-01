<div align="center">

<img src="assets/logo.svg" alt="gh-tui logo" width="128">

# gh-tui

An offline terminal queue demo for GitHub-themed work.<br>
It uses fictional sample data and makes no network requests.

**[Website](https://rouri404.github.io/gh-tui/)** · [Quick start](#quick-start) · [Keys](#keys) · [Docs](#documentation) · [Português](README.pt-BR.md)

</div>

> [!NOTE]
> Built for the GitHub Copilot Day sweepstakes (December 2026) with GitHub Copilot Fusion. #CopilotFusionSweepstakes

<img src="assets/screenshot.png" alt="gh-tui showing a fictional queue and a workflow that has not run" width="100%">

## How it works

1. Start the offline demo.
2. Move through the fictional queue or filter by repository, title, or reason.
3. Open an item to inspect its sample details. Scheduled-run detection is planned.

## Keys

| Key | Action |
| --- | --- |
| `j` / `↓` | Move down in the queue |
| `k` / `↑` | Move up in the queue |
| `g` / `Home` | Select the first queue item |
| `G` / `End` | Select the last queue item |
| `Enter` | Open the selected item, or apply a filter |
| `/` | Start a filter |
| Text / paste | Add text to the active filter |
| `Backspace` / `Ctrl+H` | Remove the last character from the filter |
| `Esc` | Clear or cancel a filter; return from the detail or help screen |
| `?` | Open contextual help, or return from help |
| `q` / `Ctrl+C` | Quit (`q` outside the filter; `Ctrl+C` at any time) |

## Quick start

Requires Go 1.26 and an interactive terminal at least 60 columns wide and 15 rows tall. The preview panel appears at 120 columns.

```bash
git clone https://github.com/rouri404/gh-tui.git
cd gh-tui
go build -o gh-tui ./cmd/gh-tui
./gh-tui --demo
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
