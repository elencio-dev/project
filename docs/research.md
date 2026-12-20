# Pesquisa de mercado e base legal

> Pesquisa de 2026-12-19. **Aviso de honestidade:** a demanda por este produto é **inferida, não validada**. Esta versão (Brasil) se baseia em poucas buscas; as conclusões jurídicas devem ser conferidas com um advogado antes de qualquer cobrança real.
>
> **Histórico:** a primeira versão do projeto mirava a UE (Diretiva 2011/7/UE, juros do BCE + 8 p.p., 40 EUR fixos). Foi substituída porque o público está no Brasil, onde essa regra não se aplica. A pesquisa europeia anterior está no histórico do Git.

## 1. A dor

Freelancers, MEIs e pequenas empresas vendem a prazo e não têm processo para cobrar quem atrasa. Não sabem o que podem cobrar a mais nem têm um texto pronto.

- Serasa Experian: em abril de 2026 havia cerca de 8,52 milhões de empresas inadimplentes; o fim de 2025 registrou 8,9 milhões, o maior nível da série, e as micro e pequenas empresas somam cerca de 96% delas. <https://www.serasaexperian.com.br/sala-de-imprensa/indicadores/recorde-historico-empresas-encerraram-2025-com-rdollar-213-bilhoes-em-dividas-e-inadimplencia-no-maior-patamar-ja-registrado-aponta-serasa-experian/>
- Sebrae (Pulso dos Pequenos Negócios, março de 2024): 1 em cada 4 pequenos negócios estava inadimplente; entre MEIs, dívidas em atraso chegavam a cerca de 63% das despesas. <https://fenacon.org.br/noticias/um-a-cada-quatro-pequenos-negocios-esta-inadimplente/>
- **Ressalva:** são números de *inadimplência de empresas* (dívidas em atraso), não de atraso de clientes. Servem de contexto, não provam a dor específica. Não achei levantamento do Sebrae de 2026 sobre atraso de clientes de MEIs.

## 2. Base legal (o que a pesquisa confirmou e o que não)

- **Lei 14.905/2024** alterou o Código Civil. Quando não há taxa convencionada, os juros de mora seguem a **taxa legal (Selic menos IPCA)** (art. 406), e a **correção monetária** usa o IPCA (art. 389). Vigência a partir de 30/08/2024. Comentaristas apontam que a conta pode dar **juros zero** quando o IPCA supera a Selic. <https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2024/Lei/L14905.htm>, <https://www.machadomeyer.com.br/inteligencia-juridica/contencioso/atualizacao-monetaria-e-aplicacao-de-juros-mudancas-no-cc>
- **Multa e juros por contrato:** na prática, entre empresas e autônomos, multa e juros valem o que foi combinado. **A pesquisa não confirmou** um texto de lei que imponha multa de 2% em dívidas entre empresas; o 2% aparece no condomínio (art. 1.336, §1º) e, pelo meu conhecimento geral (não verificado na pesquisa), como teto da multa de mora do consumidor no CDC (art. 52, §1º). Por isso o Devido pede multa e juros em cada fatura em vez de embutir valores.
- Os padrões **2% de multa e 1% ao mês de juros** são convenção de mercado em contratos, usados como sugestão. Não são automáticos.
- **Decisão de produto:** o MVP não calcula taxa legal nem correção monetária (índices mensais). Está no [roadmap](roadmap.md).

## 3. Concorrência e lacuna

- Plataformas de cobrança (Asaas e semelhantes) emitem boleto/Pix e cobram por transação: Asaas informa conta sem mensalidade e tarifas por cobrança recebida (valores variam entre fontes; Pix era 64% do volume da base do Asaas em 2026, dado do próprio fornecedor). <https://www.asaas.com/precos-e-taxas>, <https://blog.asaas.com/?p=281905>
- Elas resolvem *receber*. A lacuna hipotética é o *seguimento de quem atrasa*: calcular multa e juros do contrato e escrever a mensagem na fase certa, para quem já emite nota em outro sistema. **Não pesquisei a fundo** ferramentas brasileiras de régua de cobrança (Conta Azul, etc.); a lacuna pode não existir.

## 4. Preço (hipótese, não testada)

Grátis até 5 faturas ativas; plano pago de aproximadamente R$ 29–49/mês (lembretes automáticos, importação CSV). Sem base de pesquisa além da comparação com tarifas por transação.

## 5. Plano de validação

1. Entrevistar 15–20 freelancers/MEIs: quantas faturas atrasam, o que fazem hoje, quanto pagariam.
2. Medir a conversão da landing (calculadora grátis → cadastro).
3. Fazer 5 cobranças reais assistidas e medir o valor recuperado.
4. Só então construir envio automático e importações.

## 6. Limitações

- Poucas buscas; fontes de mercado são notícias e comunicados de fornecedores.
- Não foi verificado o texto consolidado do Código Civil nem a jurisprudência do STJ sobre multa entre empresas.
- Não é aconselhamento jurídico.
