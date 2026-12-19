# Publicar (full-stack)

A aplicação tem **duas partes**:

| Parte | O que é | Onde corre |
|---|---|---|
| **Site público** (`site/`) | Landing + calculadora (HTML/JS estático) | **GitHub Pages** — `https://elencio-dev.github.io/project/` |
| **Aplicação** (`cmd/devido`) | Contas, faturas, cartas (Go + SQLite) | Qualquer host que corra Docker/binário com volume persistente. Configuração pronta para **Fly.io** (`fly.toml`) |

O GitHub Pages só serve ficheiros estáticos, por isso **não pode** correr o backend. O site estático liga-se à aplicação através do botão de CTA (variável `APP_URL`).

## 1. Site no GitHub Pages
Já configurado por `.github/workflows/pages.yml` (corre a cada alteração em `site/` ou `internal/web/static/`).
- Em *Settings → Pages* a origem deve ser **GitHub Actions** (já ativada).
- Para ligar os botões à aplicação: *Settings → Secrets and variables → Actions → Variables* → `APP_URL = https://<a-sua-app>` (tem de começar por `https://`). Volte a correr o workflow *pages*.
- Sem `APP_URL`, os botões apontam para o GitHub (a app ainda não está no ar).

## 2. Aplicação no Fly.io
Requer uma conta Fly.io (não criada automaticamente).

```bash
fly auth login
fly launch --no-deploy --copy-config --name <nome-unico>   # ajuste `app` em fly.toml
fly volumes create devido_data --size 1 --region mad
fly secrets set DEVIDO_REFERENCE_RATE=2.65                 # taxa do BCE do semestre
fly deploy
```

Deploy automático a cada merge em `main`: crie um token (`fly tokens create deploy`), guarde-o como segredo `FLY_API_TOKEN` e defina a variável de repositório `FLY_DEPLOY=true` (workflow `deploy-backend`).

Depois de publicada:
1. Defina `APP_URL` (passo 1) para o URL do Fly.
2. `DEVIDO_ALLOWED_ORIGINS` já inclui `https://elencio-dev.github.io` (origem do site estático).

## Variáveis relevantes em produção
| Variável | Valor |
|---|---|
| `DEVIDO_SECURE_COOKIES` | `true` (HTTPS obrigatório) |
| `DEVIDO_CLIENT_IP_HEADER` | `Fly-Client-IP` — sem isto, o limite de tentativas veria todos os utilizadores como o IP do proxy |
| `DEVIDO_ALLOWED_ORIGINS` | origens extra para POST (vírgulas) |
| `DEVIDO_REFERENCE_RATE` | taxa do BCE do semestre aplicável |

## Outro host
Qualquer plataforma com Docker serve: construa a imagem (`docker build -t devido .`), monte um volume em `/data` e coloque um proxy HTTPS à frente. Use `DEVIDO_CLIENT_IP_HEADER` **apenas** se o proxy definir e sobrescrever esse cabeçalho.

## Cópias de segurança
O estado é o ficheiro SQLite em `/data/devido.db`. Use snapshots de volume (`fly volumes snapshots`) ou `sqlite3 .backup`.
