# Guia de utilização

1. **Criar conta** em `/register` (nome, e-mail, palavra-passe com 10+ caracteres). O nome assina as cartas.
2. **Adicionar faturas** em *Nova fatura*: número, cliente, valor em EUR (`1234,56` ou `1234.56`), emissão e vencimento. O vencimento sugerido é emissão + 30 dias; pode alterá-lo.
3. No **painel**, cada fatura mostra o estado (no prazo / vence em breve / em atraso), juros acumulados, total a cobrar e a ação sugerida:
   - 1–6 dias: lembrete cordial
   - 7–20 dias: aviso firme
   - 21+ dias: interpelação formal (com juros e indemnização)
4. **Carta**: abra a carta da fatura, escolha PT/EN e use *Copiar texto*; cole no seu e-mail.
5. **Marcar paga** quando receber; a fatura sai dos totais por receber.

Os cartões do topo somam o por receber, as faturas em atraso, os juros acumulados, a indemnização fixa e o total reclamável.

## Ajustar a taxa

Defina `DEVIDO_REFERENCE_RATE` (em %) com a taxa de referência do BCE em vigor a 1 de janeiro ou 1 de julho do semestre aplicável, e reinicie. O painel mostra a taxa usada.

## Avisos

- Os juros e a indemnização aplicam-se a **transações comerciais entre empresas/profissionais**, não a consumidores.
- O credor não é obrigado a reclamar juros; a diretiva admite acordos contratuais. Verifique a lei do seu país e o seu contrato.
