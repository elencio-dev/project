# Faxina

[![ci](https://github.com/elencio-dev/project/actions/workflows/ci.yml/badge.svg)](https://github.com/elencio-dev/project/actions/workflows/ci.yml)

Ferramenta local para **liberar espaço em disco no seu ambiente de desenvolvimento** (WSL/Linux/macOS). Ela encontra o que a sua máquina acumula sem você perceber (caches do npm, pip, Go, Playwright, `node_modules` e `target` de projetos parados, lixo do Docker), mostra o quanto cada item ocupa e **só apaga o que você marcar e confirmar**.

![Faxina](docs/screenshot.png)

## Por que existe

No WSL, o disco virtual do Linux cresce sem parar e o Windows (`C:`) fica sem espaço. Num notebook real, o diagnóstico foi: `C:` a 93% de uso, ~29 GB só de caches, ~20 GB de imagens Docker recuperáveis e dezenas de `node_modules` de projetos antigos. Quase tudo regenerável, mas ninguém lembra de limpar. Veja o [PRD](docs/prd.md).

## Uso

Requisitos: Go 1.26+.

```bash
go run ./cmd/faxina scan        # lista o que pode ser liberado; NÃO apaga nada
go run ./cmd/faxina             # abre a interface web local no navegador (--no-browser para só imprimir o link)
```

Ou compile um binário único: `make build` (gera `bin/faxina`, sem CGO).

Na interface: escolha há quantos dias um projeto está parado, clique em **Escanear**, marque os itens (há o atalho **Selecionar seguros**) e confirme na caixa de diálogo.

## Segurança em uma frase

O Faxina só apaga caminhos que ele mesmo achou e **revalidou no momento de apagar**; a interface só envia IDs, nunca caminhos. Detalhes e testes em [docs/security.md](docs/security.md).

## Documentação

- [PRD (problema, escopo, decisões)](docs/prd.md)
- [Arquitetura](docs/architecture.md)
- [Segurança](docs/security.md)
- [Design e UX](docs/design.md)
- [Guia de uso e do que cada item significa](docs/usage.md)
- [Mudanças](CHANGELOG.md)

## Contribuir

Contribuições são bem-vindas: comece pelo [guia de contribuição](CONTRIBUTING.md), que explica como testar sem risco e como adicionar um cache. Falhas de segurança: [SECURITY.md](SECURITY.md).

## Licença

Veja [LICENSE](LICENSE).

Licenças de terceiros (IBM Plex Sans e JetBrains Mono, SIL OFL; Lucide, ISC) em [third_party/](third_party/).
