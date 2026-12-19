# Devido

Ferramenta web para **freelancers e microempresas da UE cobrarem faturas em atraso**: calcula os juros de mora e a indemnização fixa da [Diretiva 2011/7/UE](https://www.legislation.gov.uk/eudr/2011/7/body), indica o estágio de cobrança de cada fatura e gera a carta certa (português ou inglês).

- Independente de Xero/QuickBooks: introduza as faturas em segundos.
- Dinheiro em **centavos inteiros** (sem erros de vírgula flutuante), regras da diretiva testadas.
- Binário único, SQLite embutido (sem CGO), HTML renderizado no servidor (sem build de frontend).
- Segurança por omissão: sessões, CSRF, CSP estrita, bcrypt, limite de tentativas.

> **Estado:** MVP. A procura de mercado é uma hipótese inferida de pesquisa — leia [docs/research.md](docs/research.md) antes de investir mais. Não constitui aconselhamento jurídico.

## Arranque rápido

Requisitos: Go 1.26+ (ou Docker).

```bash
make run          # http://127.0.0.1:8080 (cookies não-Secure, só para desenvolvimento)
make test         # testes com -race
```

Com Docker:

```bash
docker build -t devido .
docker run --rm -p 8080:8080 -v devido-data:/data \
  -e DEVIDO_REFERENCE_RATE=2.65 -e DEVIDO_SECURE_COOKIES=false devido
```

Em produção, sirva **sempre por HTTPS** (proxy reverso) e deixe `DEVIDO_SECURE_COOKIES=true` (valor por omissão).

## Publicar

- **Site + calculadora grátis:** GitHub Pages (`site/`), publicado por GitHub Actions.
- **Aplicação (Go + SQLite):** Docker / Fly.io — ver [docs/deploy.md](docs/deploy.md).

## Configuração

| Variável | Omissão | Descrição |
|---|---|---|
| `DEVIDO_ADDR` | `127.0.0.1:8080` | Endereço de escuta |
| `DEVIDO_DB` | `devido.db` | Ficheiro SQLite |
| `DEVIDO_REFERENCE_RATE` | `2.65` | Taxa de referência do BCE em %, a do semestre aplicável. **Mantenha-a atualizada** |
| `DEVIDO_SECURE_COOKIES` | `true` | Cookie `Secure` + HSTS (exige HTTPS) |
| `DEVIDO_ALLOW_REGISTRATION` | `true` | Permite criar contas novas |
| `DEVIDO_ALLOWED_ORIGINS` | — | Origens extra aceites em POST (vírgulas), ex.: o site no GitHub Pages. Em desenvolvimento, `localhost`/`127.0.0.1`/`[::1]` já são aceites |
| `DEVIDO_CLIENT_IP_HEADER` | — | Cabeçalho do proxy com o IP real (ex.: `Fly-Client-IP`), para o limite de tentativas |

## Como funciona o cálculo

`juros = capital × (referência + 8 p.p.) × dias / 365` (juros simples, arredondados ao centavo, a partir do dia seguinte ao vencimento) e `40 EUR` de indemnização fixa quando há atraso. Detalhes e limitações em [docs/architecture.md](docs/architecture.md).

## Documentação

- [Pesquisa de mercado e escolha da ideia](docs/research.md)
- [Arquitetura e decisões técnicas](docs/architecture.md)
- [Segurança](docs/security.md)
- [Design e UX](docs/design.md)
- [Publicar](docs/deploy.md)
- [Guia de utilização](docs/usage.md)
- [Roadmap](docs/roadmap.md)
- [Contribuir e fluxo Git](CONTRIBUTING.md)
