<div align="center">

<img src="assets/logo.svg" alt="Logo do gh-tui" width="128">

# gh-tui

Um demo offline de fila no terminal para atividades com tema do GitHub.<br>
Usa dados fictícios e não faz requisições de rede.

**[Site](https://rouri404.github.io/gh-tui/)** · [Início rápido](#início-rápido) · [Teclas](#teclas) · [Documentação](#documentação) · [English](README.md)

</div>

> [!NOTE]
> Feito para o sorteio do GitHub Copilot Day (dezembro de 2026) com o GitHub Copilot Fusion. #CopilotFusionSweepstakes

<img src="assets/screenshot.png" alt="gh-tui mostrando uma fila fictícia e uma execução de workflow que não aconteceu" width="100%">

## Como funciona

1. Inicie o demo offline.
2. Navegue pela fila fictícia ou filtre por repositório, título ou motivo.
3. Abra um item para ver os detalhes de exemplo. A detecção de execuções agendadas está planejada.

## Teclas

| Tecla | Ação |
| --- | --- |
| `j` / `↓` | Descer na fila |
| `k` / `↑` | Subir na fila |
| `g` / `Home` | Selecionar o primeiro item da fila |
| `G` / `End` | Selecionar o último item da fila |
| `Enter` | Abrir o item selecionado ou aplicar um filtro |
| `/` | Iniciar um filtro |
| Texto / colagem | Adicionar texto ao filtro ativo |
| `Backspace` / `Ctrl+H` | Apagar o último caractere do filtro |
| `Esc` | Limpar ou cancelar um filtro; voltar dos detalhes ou da ajuda |
| `?` | Abrir a ajuda contextual ou voltar da ajuda |
| `q` / `Ctrl+C` | Sair (`q` fora do filtro; `Ctrl+C` a qualquer momento) |

## Início rápido

Requer Go 1.26 e um terminal interativo com pelo menos 60 colunas e 15 linhas. O painel de prévia aparece a partir de 120 colunas.

```bash
git clone https://github.com/rouri404/gh-tui.git
cd gh-tui
go build -o gh-tui ./cmd/gh-tui
./gh-tui --demo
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
