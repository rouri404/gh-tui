# gh-tui

Demo original de uma fila unificada no terminal, totalmente offline.

O demo usa itens inventados e inclui navegação por teclado, prévia do item
selecionado, filtro e ajuda contextual. Não faz login, não lê credenciais e não
acessa a rede.

## Executar

```bash
go build -o gh-tui ./cmd/gh-tui
./gh-tui --demo
```

A interface precisa de um terminal interativo. Pressione `?` para ver as teclas
disponíveis na tela atual.

## O que inclui

- Uma tela Fila com exemplos fictícios de PRs, issues e workflows.
- Seleção com `j`/`k` ou setas.
- `Enter` abre a prévia; `Esc` volta para a fila.
- `/` filtra a fila de exemplo.
- `?` abre a ajuda; `q` encerra.
- Fila e prévia lado a lado a partir de 120 colunas.
- Aviso para terminais menores que 60 colunas ou 15 linhas.

## Desenvolvimento

```bash
just check
go run ./cmd/gh-tui --demo
```

A página do projeto está publicada em
[https://rouri404.github.io/gh-tui/](https://rouri404.github.io/gh-tui/). O
site estático fica em `site/`, com publicação pelo workflow
`.github/workflows/pages.yml`.

## Licença

MIT. Consulte [LICENSE](LICENSE).
