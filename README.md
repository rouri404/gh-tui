# gh-tui

An independent, offline demo of a GitHub-themed terminal queue. It uses
fictional sample data and makes no network requests.

![Sample gh-tui queue](site/queue-preview.svg)

## Run

Requires Go 1.26 and an interactive terminal.

```bash
git clone https://github.com/rouri404/gh-tui.git
cd gh-tui
go build -o gh-tui ./cmd/gh-tui
./gh-tui --demo
```

The demo includes keyboard navigation, filtering, contextual help, and a
selected-item preview. Press `?` to see the commands for the current view.

## Development

`just` is optional. The checks can also run directly:

```bash
go test -race ./...
go vet ./...
```

The project page is published at
[https://rouri404.github.io/gh-tui/](https://rouri404.github.io/gh-tui/).
The static site is in `site/`.

## License

MIT. See [LICENSE](LICENSE).
