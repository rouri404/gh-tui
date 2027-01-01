# gh-tui

Demo offline e independente de uma fila de terminal com tema do GitHub. Usa
dados fictícios e não faz requisições de rede.

![Fila de exemplo do gh-tui](site/queue-preview.svg)

## Executar

Requer Go 1.26 e um terminal interativo.

```bash
git clone https://github.com/rouri404/gh-tui.git
cd gh-tui
go build -o gh-tui ./cmd/gh-tui
./gh-tui --demo
```

O demo inclui navegação por teclado, filtro, ajuda contextual e prévia do item
selecionado. Pressione `?` para ver os comandos da tela atual.

## Desenvolvimento

`just` é opcional. Também é possível executar as verificações diretamente:

```bash
go test -race ./...
go vet ./...
```

A página do projeto está publicada em
[https://rouri404.github.io/gh-tui/](https://rouri404.github.io/gh-tui/).
O site estático fica em `site/`.

## Licença

MIT. Consulte [LICENSE](LICENSE).
