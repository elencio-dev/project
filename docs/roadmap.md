# Roadmap

Ordenado por valor para validar a hipótese (ver [research.md](research.md#plano-de-validação)).

## Antes de investir mais
- [ ] Entrevistas com 15–20 usuários-alvo e landing page com lista de espera.

## Próximos passos de produto
1. **Taxa legal e correção monetária**: tabela mensal de Selic e IPCA para faturas sem multa/juros no contrato (art. 389 e 406 do Código Civil).
2. **Importação CSV** de faturas (e planilhas de emissores de nota).
3. **Envio de e-mails** com SMTP/API transacional e sequência automática (D+1, D+7, D+21), com histórico de envios.
4. Eliminação de conta e exportação de dados (LGPD).
5. Recuperação de senha e verificação de e-mail; 2FA.
6. Planos pagos (hipótese: grátis até 5 faturas ativas; ≈R$ 29–49/mês) com Pix/boleto (ex.: Asaas).
7. Marcação pessoa jurídica/consumidor por cliente (teto de 2% do CDC) e outras moedas.

## Técnico
- Limitador de tentativas partilhado (Redis) ou no proxy; confiança em `X-Forwarded-For`.
- Migrações versionadas; opção Postgres.
- Métricas e tracing.
