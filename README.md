# Devido

Ferramenta web para **freelancers, MEIs e pequenas empresas cobrarem faturas atrasadas no Brasil**: calcula a multa e os juros de mora do seu contrato (em R$), indica a fase de cobrança de cada fatura e gera a mensagem certa, pronta para copiar, enviar pelo WhatsApp ou abrir no e-mail.

- Independente de ERP: cadastre as faturas em segundos.
- Dinheiro em **centavos inteiros** (sem erro de ponto flutuante), cálculo testado em Go e JavaScript com os mesmos vetores.
- Binário único, SQLite embutido (sem CGO), HTML renderizado no servidor (sem build de frontend).
- Poppins e ícones Lucide servidos localmente: sem CDN, sem rastreamento, CSP estrita.
- Segurança por padrão: sessões, CSRF, CSP estrita, bcrypt, limite de tentativas.

> **Estado:** MVP. A demanda de mercado é uma hipótese inferida de pesquisa; leia [docs/research.md](docs/research.md) antes de investir mais. Não constitui aconselhamento jurídico.

## Início rápido

Requisitos: Go 1.26+ (ou Docker).

```bash
make run          # http://127.0.0.1:8080 (cookies não-Secure, só para desenvolvimento)
make test         # testes com -race
```

Com Docker:

```bash
docker build -t devido .
docker run --rm -p 8080:8080 -v devido-data:/data -e DEVIDO_SECURE_COOKIES=false devido
```

Em produção, sirva **sempre por HTTPS** (proxy reverso) e deixe `DEVIDO_SECURE_COOKIES=true` (padrão).

## Publicar

- **Site + calculadora grátis:** GitHub Pages (`site/`), publicado por GitHub Actions.
- **Aplicação (Go + SQLite):** Docker / Fly.io (região São Paulo), ver [docs/deploy.md](docs/deploy.md).

## Configuração

| Variável | Padrão | Descrição |
|---|---|---|
| `DEVIDO_ADDR` | `127.0.0.1:8080` | Endereço de escuta |
| `DEVIDO_DB` | `devido.db` | Arquivo SQLite |
| `DEVIDO_SECURE_COOKIES` | `true` | Cookie `Secure` + HSTS (exige HTTPS) |
| `DEVIDO_ALLOW_REGISTRATION` | `true` | Permite criar contas novas |
| `DEVIDO_ALLOWED_ORIGINS` | — | Origens extras aceitas em POST (vírgulas), ex.: o site no GitHub Pages. Em desenvolvimento, `localhost`/`127.0.0.1`/`[::1]` já são aceitos |
| `DEVIDO_CLIENT_IP_HEADER` | — | Cabeçalho do proxy com o IP real (ex.: `Fly-Client-IP`), para o limite de tentativas |

Multa e juros **não** são configuração do servidor: cada fatura guarda os do seu contrato (padrão sugerido: 2% e 1% ao mês).

## Como funciona o cálculo

- `multa = valor × multa%`, cobrada uma única vez quando há atraso.
- `juros = valor × juros%/mês × dias ÷ 30` (juros simples pro rata die), ambos arredondados ao centavo (meio para cima), contando a partir do dia seguinte ao vencimento.

Exemplo: R$ 1.000,00 com 29 dias de atraso, 2% e 1% ao mês: multa R$ 20,00 + juros R$ 9,67 = **R$ 1.029,67**. Detalhes e limitações em [docs/architecture.md](docs/architecture.md).

## Documentação

- [Pesquisa de mercado e base legal](docs/research.md)
- [Arquitetura e decisões técnicas](docs/architecture.md)
- [Segurança](docs/security.md)
- [Design e UX](docs/design.md)
- [Publicar](docs/deploy.md)
- [Guia de uso](docs/usage.md)
- [Roadmap](docs/roadmap.md)
- [Contribuir e fluxo Git](CONTRIBUTING.md)

Licenças de terceiros: Poppins (SIL OFL 1.1) e Lucide (ISC) em [third_party/](third_party/).
