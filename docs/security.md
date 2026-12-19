# Segurança

Modelo de ameaça resumido para um serviço público com contas e dados financeiros de baixo volume.

| Risco | Mitigação | Teste |
|---|---|---|
| Palavras-passe expostas | bcrypt (custo 12), 10–72 caracteres | `TestRegistrationValidation…` |
| Enumeração de contas | Mensagens genéricas no login/registo; hash falso para igualar tempo de resposta | `TestLoginAndLogout` |
| Força bruta | Limite de 10 tentativas/min por IP em login e registo (429) | `TestLoginRateLimit` |
| Roubo de sessão | Token de 256 bits, só o hash SHA-256 na BD; cookie `HttpOnly`, `SameSite=Lax`, `Secure` + HSTS em produção; expiração 14 dias | `TestSessionCookieFlags`, `TestTokenStoredHashedOnly` |
| CSRF | Token por sessão em todos os POST autenticados (comparação em tempo constante) + `http.CrossOriginProtection` em qualquer POST (usa `Sec-Fetch-Site`, com *fallback* para `Origin`; origens extra só por `DEVIDO_ALLOWED_ORIGINS`) | `TestCSRFRequiredOnPost`, `TestCrossOriginPostRejected` |
| XSS | `html/template` (escape automático), CSP `default-src 'self'` sem inline | `TestFullFlow…Escaping`, `TestSecurityHeaders` |
| Clickjacking | `frame-ancestors 'none'`, `X-Frame-Options: DENY` | `TestSecurityHeaders` |
| IDOR | Todas as consultas de faturas filtram por `user_id`; 404 para ids alheios | `TestUsersCannotAccessEachOthersInvoices`, `TestInvoiceCRUDAndOwnership` |
| Injeção SQL | Apenas consultas parametrizadas | revisão + testes de BD |
| Abuso de recursos | Corpo ≤ 64 KiB; timeouts de leitura/escrita/idle no servidor | — |
| Cache de dados privados | `Cache-Control: no-store` fora de `/static` | `TestStaticServedWithoutNoStore` |
| Fugas em logs | Registo só de método, caminho (sem query) e estado | revisão |

## Responsabilidades do operador

- Servir **apenas por HTTPS** (proxy reverso: Caddy, nginx…). Com `DEVIDO_SECURE_COOKIES=true`, sem HTTPS o login não funciona (por desenho).
- O limitador usa `RemoteAddr`. Atrás de um proxy, defina `DEVIDO_CLIENT_IP_HEADER` com o cabeçalho que **o proxy define e sobrescreve** (ex.: `Fly-Client-IP`); nunca use um cabeçalho que o cliente possa forjar.
- Faça cópias de segurança do ficheiro SQLite (`DEVIDO_DB`) e proteja o volume.
- RGPD: a aplicação guarda nome e e-mail dos utilizadores e nomes de clientes/valores das faturas. Defina base legal, política de retenção e processo de apagamento (a eliminação do utilizador em cascata está na BD, mas **ainda não há ecrã de eliminação de conta** — ver roadmap).

## Limitações conhecidas

- O limite de tentativas é em memória (por processo); não protege instalações com várias réplicas.
- Sem verificação de e-mail, recuperação de palavra-passe nem 2FA.
- Os pedidos de login/registo não levam token CSRF (não há sessão); a defesa é `SameSite=Lax` + verificação de `Origin`.

Para reportar vulnerabilidades, abra um *security advisory* privado no repositório do GitHub.
