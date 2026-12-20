# Arquitetura

```
cmd/devido            ponto de entrada: configuração por env, arranque/paragem graciosa
internal/latepay      multa, juros de mora e estágios de cobrança (puro, sem I/O)
internal/letters      modelos de mensagens PT-BR/EN por estágio
internal/store        SQLite: usuários, sessões, faturas (consultas parametrizadas)
internal/web          HTTP: rotas, middleware de segurança, templates e estáticos embutidos
                      (static/calc.js é a versão JS do cálculo, testada contra os mesmos vetores do Go)
site/                 landing estática + calculadora (GitHub Pages)
```

## Decisões e porquê

| Decisão | Motivo |
|---|---|
| **Go**, biblioteca padrão (`net/http`, `html/template`) | Binário único e estático, poucas dependências, baixa superfície de ataque, fácil de testar com `httptest` |
| **SQLite** (`modernc.org/sqlite`, Go puro) | Sem CGO ⇒ cross-compile e imagem `scratch`/distroless; ideal para um serviço pequeno. Migrar para Postgres é uma troca localizada em `internal/store` |
| **HTML no servidor**, sem SPA | Menos código, sem cadeia de build/npm, CSP estrita sem `unsafe-inline`; um único `app.js` pequeno |
| **Centavos inteiros** + `math/big` no cálculo | Dinheiro não pode usar `float`; `big` elimina overflow para valores até 10^11 centavos |
| **Sessões no servidor** (token aleatório, só o hash na BD) | Revogação imediata (logout/expiração) e nenhum segredo recuperável de um dump da BD |
| **Domínio isolado** (`latepay`, `letters`) | Regras de cobrança testáveis sem HTTP nem BD |

## Cálculo (internal/latepay)

- `multa = round_half_up(valor × multaBP / 10 000)`, só quando `dias > 0`.
- `juros = round_half_up(valor × jurosMensaisBP × dias / (10 000 × 30))` (simples, pro rata die, mês de 30 dias).
- Os dias contam a partir do dia **seguinte** ao vencimento; hora e fuso são ignorados (datas em UTC).
- Taxas em pontos-base inteiros, de 0 a 100% (10 000 bp). Cada fatura guarda as suas (`multa_bp`, `juros_bp`); padrão 200 e 100.
- Estágios: 1–6 dias cordial · 7–20 firme · 21+ formal.

### Limitações conhecidas (deliberadas no MVP)

- Só **BRL**. A aplicação não distingue cliente pessoa jurídica de consumidor (o CDC limita a multa a 2% para consumidor).
- **Sem correção monetária** (IPCA) e **sem taxa legal** (Selic − IPCA, art. 406 do Código Civil na redação da Lei 14.905/2024): esses índices mudam todo mês e a conta só vale quando o contrato é omisso. Evolução possível: tabela de índices (ver roadmap).
- Juros simples. Contratos com juros compostos ou capitalização não são cobertos.
- Não envia mensagens: gera o texto para copiar, WhatsApp ou e-mail.
- Fuso: todas as datas são tratadas como UTC.

## Dados

`users` (e-mail único em minúsculas), `sessions` (hash SHA-256 do token, CSRF, expiração), `invoices` (`amount_cents > 0`, `multa_bp`/`juros_bp` entre 0 e 10 000, datas ISO, `paid_at` nulo se por pagar). Chaves estrangeiras com `ON DELETE CASCADE`; WAL ativo.

## Rotas

| Método | Caminho | Auth | Descrição |
|---|---|---|---|
| GET | `/`, `/login`, `/register` | não | páginas públicas |
| POST | `/login`, `/register` | não | autenticação (limite de tentativas por IP) |
| POST | `/logout` | sim + CSRF | termina a sessão |
| GET | `/invoices?f=late\|open\|paid`, `/invoices/new` | sim | painel (com filtros) e formulário |
| POST | `/invoices/new` | sim + CSRF | cria fatura |
| POST | `/invoices/demo` | sim + CSRF | cria 3 faturas de exemplo (só se a conta estiver vazia) |
| POST | `/invoices/{id}/paid` · `/delete` | sim + CSRF | só sobre faturas do próprio usuário |
| GET | `/invoices/{id}/letter?lang=pt\|en` | sim | mensagem do estágio atual (com links de WhatsApp e e-mail) |
| GET | `/healthz` | não | verificação de saúde (ping à BD) |

## Testes

`go test -race ./...` cobre: multa e juros (valores conhecidos, arredondamento, limites), migração do banco, datas, mensagens, isolamento entre usuários na BD e no HTTP, expiração de sessões, CSRF, origem cruzada, XSS (escape), flags do cookie, limite de tentativas, validação de formulários e `healthz`.
