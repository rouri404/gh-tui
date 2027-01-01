# gh-tui

An original, offline terminal demo of a unified work queue.

The demo uses invented sample items and includes keyboard navigation, a
selected-item preview, filtering, and contextual help. It does not sign in,
read credentials, or make network requests.

## Run

```bash
go build -o gh-tui ./cmd/gh-tui
./gh-tui --demo
```

The interface requires an interactive terminal. Press `?` for the keys that
work in the current view.

## Included

- One queue screen with fictional review, issue, and workflow examples.
- Selection with `j`/`k` or arrow keys.
- `Enter` opens the selected item's preview; `Esc` returns to the queue.
- `/` filters the sample queue.
- `?` opens keyboard help; `q` exits.
- Two-column queue and preview at 120 columns or wider.
- Small-terminal message below 60 columns or 15 rows.

## Development

```bash
just check
go run ./cmd/gh-tui --demo
```

The project page is published at
[https://rouri404.github.io/gh-tui/](https://rouri404.github.io/gh-tui/). Its
static source is in `site/`, with deployment handled by
`.github/workflows/pages.yml`.

## License

MIT. See [LICENSE](LICENSE).
