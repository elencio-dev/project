# Roadmap

Ordenado por valor para validar a hipótese (ver [research.md](research.md#plano-de-validação)).

## Antes de investir mais
- [ ] Entrevistas com 15–20 utilizadores-alvo e landing page com lista de espera.

## Próximos passos de produto
1. **Tabela de taxas por semestre** (1 jan/1 jul) e por país, em vez de uma taxa global.
2. **Importação CSV** de faturas (e SAF-T PT).
3. **Envio de e-mails** com SMTP/API transacional e sequência automática (D+1, D+7, D+21), com registo de envios.
4. Eliminação de conta e exportação de dados (RGPD).
5. Recuperação de palavra-passe e verificação de e-mail; 2FA.
6. Planos pagos (hipótese: grátis até 5 faturas ativas; ≈9–15 EUR/mês) com Stripe.
7. Suporte a outras moedas e regras nacionais; marcação B2B/B2C por cliente.

## Técnico
- Limitador de tentativas partilhado (Redis) ou no proxy; confiança em `X-Forwarded-For`.
- Migrações versionadas; opção Postgres.
- Métricas e tracing.
