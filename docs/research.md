# Pesquisa de mercado e escolha da ideia

> Data da pesquisa: 2026-12-19. Método: pesquisas web (resultados abaixo). **Aviso de honestidade:** quase todas as fontes de "ideias de micro-SaaS" são conteúdo de marketing de fornecedores; os números de receita são autodeclarados. A **procura por esta solução é inferida, não validada** — ver [plano de validação](#plano-de-validação).

## 1. Critérios

Procurámos uma dor que: (a) custa dinheiro real e mensurável a quem a tem; (b) é recorrente; (c) tem comprador claro e disposição para pagar; (d) cabe num produto pequeno que uma pessoa consegue construir e manter; (e) tem um fosso razoável (regras, dados ou nicho).

## 2. Candidatos avaliados

| Ideia | Dor | Evidência encontrada | Concorrência | Veredicto |
|---|---|---|---|---|
| **Cobrança de faturas em atraso com juros legais (UE)** | Freelancers/microempresas não cobram, ou não sabem o que podem reclamar | Forte, ver §3 | Chaser (≈US$259/mês), Upflow (sob consulta), Paidnice (≈US$69/mês) — todos ligados a Xero/QuickBooks | **Escolhida** |
| Prontidão para e-invoicing (ViDA/Peppol, SAF-T PT) | Obrigações novas para PMEs | Regulamentação confirmada (ViDA adotada em 11/03/2025; B2B intra-UE obrigatório desde 1/7/2030) | Muitos fornecedores grandes (Odoo, Avalara, Basware, Banqup…); prazos nacionais divergem entre fontes | Rejeitada: mercado cheio, prazos incertos, exige certificação |
| API de nicho (ex.: HTML→PDF) | Developers precisam de uma função simples | Exemplos autodeclarados (PDFShift ≈US$11k/mês) | Muita; infraestrutura e abuso | Rejeitada: sem dor localizada, risco operacional |
| Listas genéricas "50 ideias micro-SaaS" | — | Só listicles de fornecedores | — | Usadas apenas como contexto |

## 3. Evidência para a ideia escolhida

**A dor é grande e está a crescer**
- Intrum, *European Payment Report 2026*: 62% das empresas europeias já pagam tarde aos seus fornecedores porque os clientes lhes pagaram tarde; 60% exercem agora o direito a juros e compensação (42% em 2021). <https://www.intrum.com/insights/publications/epr-2026/>
- Intrum, *European Payment Report 2025* (9 150 executivos, 25 países): risco de encerramento de até 10 milhões de empresas sem melhoria económica. <https://www.intrum.com/epr2025/>
- Eurobarometer 2025: 39% das PME têm dificuldades com atrasos de pagamento. <https://futurium.ec.europa.eu/lv/node/17036>
- Observatório de Pagamentos da UE (relatório anual 2025): prazos contratuais mais longos associam-se a prazos reais mais longos em 87% dos casos. <https://single-market-economy.ec.europa.eu/smes/challenges-and-resilience/late-payment/eu-payment-observatory/observatory-analysis_en>
- A Comissão propõe tetos de 30 dias e juros/taxas automáticos — a reforma aumentará a relevância de saber o que se pode reclamar (proposta, sem versão final confirmada). Fonte: resultados do inquérito/resumos acima.

**O direito existe e é calculável**
- Diretiva 2011/7/UE: juros = taxa de referência do BCE (operações principais de refinanciamento) + pelo menos 8 pontos percentuais; indemnização fixa mínima de 40 EUR pelos custos de cobrança. O credor *não é obrigado* a reclamar. <https://www.legislation.gov.uk/eudr/2011/7/body>, <https://single-market-economy.ec.europa.eu/smes/sme-strategy/late-payment-directive_en>
- A taxa de referência aplica-se ao semestre (valor em vigor a 1 jan/1 jul), segundo a transposição irlandesa — **cada Estado-Membro pode diferir**. <https://www.gov.ie/en/department-of-enterprise-trade-and-employment/policy-information/late-payments>
- Taxa do BCE: o comunicado de outubro de 2026 indica operações principais de refinanciamento a 2,65% (a decisão de dezembro de 2026 não foi confirmada nas pesquisas). <https://ecb.europa.eu/press/pr/date/2026/html/ecb.mp261029~9a493adf17.en.html>. Por isso a taxa é **configurável**, e o programa avisa quando usa o valor por omissão.

**O problema do seguimento é comportamental, não técnico**
- Posts e guias de freelancers repetem que a cobrança de faturas é ad hoc e depende da memória; um lembrete costuma bastar. As estatísticas citadas (ex.: "85% dos freelancers são pagos tarde") vêm de fornecedores e **não foram verificadas em fonte primária**. <https://www.indiehackers.com/post/why-freelancers-get-paid-late-it-s-not-the-clients-de4db536e9>

**Concorrência e lacuna**
- Chaser: a partir de ≈US$259/mês (4 utilizadores), orientado a QuickBooks/Xero. Paidnice: a partir de ≈US$69/mês, assente em Xero. Upflow: preços só sob consulta. Fontes de terceiros — confirmar nos fornecedores. <https://resources.rework.com/tools/billing-revenue/best-payment-reminder-software-2026>, <https://www.g2.com/products/paidnice>
- **Lacuna identificada:** freelancers e microempresas que **não usam Xero/QuickBooks** (muito comum com software de faturação local), a preço de microempresa, com **juros legais calculados** e cartas prontas em português. Nenhum dos concorrentes encontrados destaca o cálculo estatutário da diretiva (não verificado exaustivamente).

## 4. Proposta de valor e monetização (hipóteses)

- **Cliente:** freelancer ou microempresa na UE (começar por Portugal) que emite poucas dezenas de faturas B2B por mês.
- **Promessa:** "Em 2 minutos sabe quanto lhe devem de verdade (com juros) e que mensagem enviar."
- **Preço hipotético (não testado):** gratuito até 5 faturas ativas; plano pago ≈ 9–15 EUR/mês (envio automático de e-mails, importação CSV/SAF-T, vários remetentes). Posicionado abaixo do Paidnice (≈US$69).
- **Risco principal:** o cliente-alvo pode preferir cobrar por telefone/WhatsApp ou não querer exigir juros por receio de perder o cliente (a própria diretiva deixa a reclamação como opção). O produto trata isto com o tom escalonado das cartas.

## 5. Plano de validação

Antes de investir mais em funcionalidades:
1. Entrevistar 15–20 freelancers/microempresas (3 perguntas: quantas faturas atrasam, o que fazem hoje, quanto pagariam para recuperar o dinheiro).
2. Publicar uma landing page com lista de espera e medir a conversão (alvo inicial ≥ 5% dos visitantes qualificados).
3. Fazer 5 cobranças reais assistidas manualmente com o produto atual e medir o valor recuperado.
4. Só então construir envio automático de e-mail e importações.

## 6. Limitações desta pesquisa

- Resultados de busca com forte presença de conteúdo SEO de fornecedores; números de receita e de atraso são autodeclarados.
- Preços dos concorrentes vêm de agregadores (Capterra/G2/roundups), podem estar desatualizados.
- Não foi confirmada a decisão do BCE de dezembro de 2026, nem a regra de taxa de cada Estado-Membro.
- Não é aconselhamento jurídico.
