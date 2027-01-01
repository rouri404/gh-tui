<div align="center">

<img src="assets/logo.svg" alt="Logo do gh-tui" width="128">

# gh-tui

Uma fila no terminal com o trabalho do GitHub que está esperando você.<br>
Usa o GitHub CLI, só escreve depois da sua confirmação, e tem um demo offline.

**[Site](https://rouri404.github.io/gh-tui/)** · [Início rápido](#início-rápido) · [Teclas](#teclas) · [Documentação](#documentação) · [English](README.md)

</div>

> [!NOTE]
> Feito para o sorteio do GitHub Copilot Day (dezembro de 2026) com o GitHub Copilot Fusion. #CopilotFusionSweepstakes

<img src="assets/screenshot.png" alt="gh-tui mostrando a fila de exemplo e uma execução de workflow que não aconteceu" width="100%">

## Como funciona

1. Rode `gh-tui`. Ele pede ao `gh` as revisões solicitadas a você, seus pull requests prontos ou bloqueados e as issues atribuídas a você.
2. Navegue pela fila ou filtre por repositório, título ou motivo.
3. Abra um item para ver os detalhes e a URL.

Aprovar, fazer merge e comentar são as únicas escritas. Aprovar e merge ficam presas ao commit que estava na tela, e o merge usa o seu método padrão no repositório.

Cada lista traz até 30 resultados, os atualizados mais recentemente primeiro. Use `gh-tui --demo` para ver dados de exemplo sem nenhuma requisição de rede. O grupo "Quietly stalled" existe só no demo: a detecção de execuções agendadas que não aconteceram está planejada.

## Teclas

| Tecla | Ação |
| --- | --- |
| `j` / `↓` | Descer na fila |
| `k` / `↑` | Subir na fila |
| `g` / `Home` | Selecionar o primeiro item da fila |
| `G` / `End` | Selecionar o último item da fila |
| `Enter` | Abrir o item selecionado ou aplicar um filtro |
| `o` | Abrir o item selecionado no GitHub, no navegador (fila ao vivo) |
| `a` | Aprovar um pull request que espera sua revisão, após digitar o número (fila ao vivo) |
| `m` | Fazer merge de um pull request pronto, após digitar o número (fila ao vivo) |
| `c` | Comentar num pull request ou issue; `Enter` publica (fila ao vivo) |
| `/` | Iniciar um filtro |
| Texto / colagem | Adicionar texto ao filtro ativo |
| `Backspace` / `Ctrl+H` | Apagar o último caractere do filtro |
| `Esc` | Limpar ou cancelar um filtro; voltar dos detalhes ou da ajuda |
| `?` | Abrir a ajuda contextual ou voltar da ajuda |
| `q` / `Ctrl+C` | Sair (`q` fora do filtro; `Ctrl+C` a qualquer momento) |

## Início rápido

Requer Go 1.26, o [GitHub CLI](https://cli.github.com) autenticado (`gh auth login`) e um terminal interativo com pelo menos 60 colunas e 15 linhas. O painel de prévia aparece a partir de 120 colunas.

```bash
git clone https://github.com/rouri404/gh-tui.git
cd gh-tui
go build -o gh-tui ./cmd/gh-tui
./gh-tui          # a sua fila
./gh-tui --demo   # dados de exemplo, offline
```

## Documentação

- [Design](docs/DESIGN.md)
- [Marca](docs/BRAND.md)
- [Decisões](docs/DECISIONS.md)
- [Protótipos](docs/PROTOTYPES.md)

## Licença

O projeto está sob a licença [MIT](LICENSE). As fontes em `site/fonts/` têm
licença SIL Open Font License; consulte os arquivos de licença nesse diretório.
gh-tui é um projeto independente e não tem vínculo com o GitHub.
