# Contribuir

Obrigado pelo interesse! Correções, novos caches, testes e melhorias na documentação são bem-vindos. Para mudanças grandes, abra antes uma issue para combinarmos o caminho.

## Preparar o ambiente

Só precisa de Go (versão em `go.mod`) em Linux, WSL ou macOS. Não há dependências externas nem build de frontend.

```bash
git clone https://github.com/elencio-dev/project.git faxina
cd faxina
make check
make run
```

`make check` roda o mesmo que a CI, menos o `govulncheck`.

## Testar sem risco

O Faxina apaga arquivos de verdade. Durante o desenvolvimento, use um HOME descartável:

```bash
mkdir -p /tmp/faxina-teste
HOME=/tmp/faxina-teste ./bin/faxina
```

(compile antes com `make build`). **Atenção:** trocar o HOME não isola o Docker. Não confirme itens do Docker nesse teste, ou ponha um script `docker` falso no início do `PATH`. Os testes automatizados usam sempre pastas temporárias e um Docker simulado.

## Onde mexer

| Quero… | Arquivo |
|---|---|
| Adicionar um cache | `internal/catalog/catalog.go` |
| Reconhecer outro artefato de projeto | `internal/projects/projects.go` |
| Mudar o que é apagado, e como | `internal/cleaner/cleaner.go`, `internal/dockerinfo/docker.go` |
| Mexer na interface | `internal/server/web/` |

A visão geral está em [docs/architecture.md](docs/architecture.md).

### Adicionar um cache

1. Acrescente uma `Rule` com o caminho relativo ao HOME, o que é e como recuperar.
2. Só entram pastas que a ferramenta recria sozinha. Se puder haver algo feito pelo usuário (como em `~/.m2/repository`), não entra.
3. Use `RiskSafe` só se o mesmo conteúdo volta; na dúvida, `RiskCaution`.
4. Se o caminho muda no macOS, acrescente-o a `macPaths`.

## Regras do projeto

- **Código que apaga** precisa de testes de recusa: link simbólico, caminho protegido, item desconhecido e item que mudou depois do escaneamento.
- O navegador só envia IDs, nunca caminhos nem argumentos.
- Só biblioteca padrão do Go; nada de CDN na interface.
- Dados do disco entram na página por `textContent`, nunca por `innerHTML`.
- Ícones: `make icons LUCIDE=<pasta lucide-static/package/icons>` e commit do `icons.svg`.

## Pull requests

- Branch `feat/…`, `fix/…` ou `docs/…`; commits no estilo [Conventional Commits](https://www.conventionalcommits.org/pt-br/).
- PRs pequenos, com testes, e a documentação atualizada quando o comportamento muda.
- `make check` precisa passar.

Falhas de segurança: veja [SECURITY.md](SECURITY.md). Ao participar, siga o [código de conduta](CODE_OF_CONDUCT.md).
