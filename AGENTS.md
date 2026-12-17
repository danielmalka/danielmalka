# AGENTS.md — danielmalka/danielmalka (perfil do GitHub)

Este repositório é só o README de perfil e o gerador dos cartões. Plano: `plano.html` em OpenBot/Shared/github-perfil (v1, 2026-12-17).

## Decisões (padrões assumidos, revertíveis pelo dono)

1. **Público:** recrutador de EM/Head; open source como prova técnica.
2. **Idioma:** só pt-BR no perfil (README, textos, alt). Inglês é direção não decidida.
3. **Projetos privados:** fora. Só o que é público entra.
4. **Estatísticas com privados:** fase 2 em diante. Hoje vale o calendário com "contribuições privadas" ligadas no GitHub; token fine-grained só leitura só se o dono criar.
5. **Gerador:** Go, neste repo, rodando em GitHub Action. Cores numa fonte única (`gen/theme/tokens.go`).

## Decisões do dono

- Open source em destaque: **só dev-harness e agendador-go**. Sem dev-harness-vscode, vikunja-plus nem encurtador-go.
- Commits em inglês (Conventional Commits), sem menção a IA, em qualquer campo.
- Paleta Arcanto (Void & Lumen), tokens iguais a `my-skills/doc-template-html-arcanto/assets/shell.css`; o teste em `gen/theme` confere.

## Convenções

- Código, comentários e docstrings em inglês; conteúdo do perfil em pt-BR.
- Só stdlib + `gopkg.in/yaml.v3`. Saída dos SVGs determinística (sem timestamps).
- Texto manual em `profile/content.yaml`. Pendência do dono aparece como `TODO(malka): ...`; não inventar conteúdo.
- `profile/*.svg` e o bloco entre `<!-- POSTS:START -->` e `<!-- POSTS:END -->` são gerados: não editar à mão.
- Verificar: `cd gen && gofmt -l . && go vet ./... && go test ./...` (`go test ./svg -update` regenera os golden).
- `GITHUB_TOKEN` só pelo ambiente; nunca em código, log ou arquivo.
