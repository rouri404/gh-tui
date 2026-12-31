# gh-tui

**Uma única tela no terminal para tudo que espera por você no GitHub.**

O `gh-tui` reúne pull requests que pedem sua revisão, issues atribuídas,
notificações e GitHub Actions. Cada linha explica o motivo da atenção e sugere
a próxima ação.

> Status: desenvolvimento ativo. A pesquisa da Fase 0 e os protótipos descartáveis
> já estão concluídos. O primeiro demo utilizável está sendo construído.

## Diferenciais

- Fila única priorizada por urgência e tempo de espera.
- PR pronto para merge separado de PR travado por CI ou conflito.
- Falhas de Actions em todos os repositórios vigiados.
- Detecção de workflow agendado que deveria ter rodado e não apareceu.
- Interface por teclado, mouse opcional e cache local.
- Sem telemetria.

## Uso previsto

```text
gh-tui
gh-tui queue --json
gh-tui cron --json
gh-tui doctor
gh-tui cache clear
```

## Desenvolvimento

As ferramentas ficam no Toolbox `csharp`; nada é instalado no host Fedora
Silverblue:

```bash
toolbox run -c csharp just check
```

## Segurança

O token nunca é registrado, enviado ao terminal como texto vindo do GitHub,
gravado no cache ou incluído em erros. Tudo que vem de títulos, comentários,
diffs e logs é tratado como texto externo.

## Licença

MIT. Consulte [LICENSE](LICENSE).
