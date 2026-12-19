# Arquitetura

```
cmd/devido            ponto de entrada: configuração por env, arranque/paragem graciosa
internal/latepay      regras da diretiva: juros, indemnização, estágios (puro, sem I/O)
internal/letters      modelos de cartas PT/EN por estágio
internal/store        SQLite: utilizadores, sessões, faturas (consultas parametrizadas)
internal/web          HTTP: rotas, middleware de segurança, templates e estáticos embutidos
                      (static/calc.js é a versão JS do cálculo, testada contra os mesmos vetores do Go)
site/                 landing estática + calculadora (GitHub Pages)
```

## Decisões e porquê

| Decisão | Motivo |
|---|---|
| **Go**, biblioteca padrão (`net/http`, `html/template`) | Binário único e estático, poucas dependências, baixa superfície de ataque, fácil de testar com `httptest` |
| **SQLite** (`modernc.org/sqlite`, Go puro) | Sem CGO ⇒ cross-compile e imagem `scratch`/distroless; ideal para um serviço pequeno. Migrar para Postgres é uma troca localizada em `internal/store` |
| **HTML no servidor**, sem SPA | Menos código, sem cadeia de build/npm, CSP estrita sem `unsafe-inline`; um único `app.js` de ~15 linhas |
| **Centavos inteiros** + `math/big` no cálculo | Dinheiro não pode usar `float`; `big` elimina overflow para capitais até 10^11 centavos |
| **Sessões no servidor** (token aleatório, só o hash na BD) | Revogação imediata (logout/expiração) e nenhum segredo recuperável de um dump da BD |
| **Domínio isolado** (`latepay`, `letters`) | Regras legais testáveis sem HTTP nem BD |

## Cálculo (internal/latepay)

- Taxa anual = referência + margem (por omissão 8 p.p.), em pontos-base inteiros.
- `juros = round_half_up(capital × taxaBP × dias / (10 000 × 365))`.
- Os dias contam a partir do dia **seguinte** ao vencimento; a hora/fuso são ignorados (datas em UTC).
- Indemnização fixa: 40 EUR sempre que `dias > 0`.
- Estágios: 1–6 dias cordial · 7–20 firme · 21+ formal (interpelação com valores).

### Limitações conhecidas (deliberadas no MVP)

- Só **EUR** e só **transações comerciais B2B** (a diretiva não cobre consumidores). A aplicação não valida o tipo de cliente.
- **Uma taxa de referência global** por instalação; a regra real fixa a taxa por semestre (1 jan/1 jul) e varia por país. Atualize `DEVIDO_REFERENCE_RATE` ou evolua para uma tabela por semestre (ver roadmap).
- Prazo contratual livre: a aplicação usa o vencimento introduzido; não verifica se excede limites legais (60 dias entre empresas, 30 para entidades públicas na diretiva — a verificar por país).
- Não envia e-mails: gera o texto para copiar.
- Fuso: todas as datas são tratadas como UTC.

## Dados

`users` (e-mail único em minúsculas), `sessions` (hash SHA-256 do token, CSRF, expiração), `invoices` (`amount_cents > 0`, datas ISO, `paid_at` nulo se por pagar). Chaves estrangeiras com `ON DELETE CASCADE`; WAL ativo.

## Rotas

| Método | Caminho | Auth | Descrição |
|---|---|---|---|
| GET | `/`, `/login`, `/register` | não | páginas públicas |
| POST | `/login`, `/register` | não | autenticação (limite de tentativas por IP) |
| POST | `/logout` | sim + CSRF | termina a sessão |
| GET | `/invoices?f=late\|open\|paid`, `/invoices/new` | sim | painel (com filtros) e formulário |
| POST | `/invoices/new` | sim + CSRF | cria fatura |
| POST | `/invoices/demo` | sim + CSRF | cria 3 faturas de exemplo (só se a conta estiver vazia) |
| POST | `/invoices/{id}/paid` · `/delete` | sim + CSRF | só sobre faturas do próprio utilizador |
| GET | `/invoices/{id}/letter?lang=pt\|en` | sim | carta do estágio atual |
| GET | `/healthz` | não | verificação de saúde (ping à BD) |

## Testes

`go test -race ./...` cobre: aritmética de juros (valores conhecidos, arredondamento, limites), datas, cartas, isolamento entre utilizadores na BD e no HTTP, expiração de sessões, CSRF, origem cruzada, XSS (escape), flags do cookie, limite de tentativas, validação de formulários e `healthz`.
