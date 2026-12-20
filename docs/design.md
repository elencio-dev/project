# Design e UX

## Referências pesquisadas (dezembro de 2026)
Fontes são guias de fornecedores — úteis como direção, não como prova de conversão.
- Padrões de landing SaaS: headline curta, um CTA principal, visual do produto no topo, números concretos perto do CTA, preços transparentes e FAQ que antecipa objeções. <https://userpilot.com/blog/saas-landing-pages/>, <https://www.indiehackers.com/post/common-design-patterns-used-by-successful-saas-landing-pages-3ac5ce41c6>, <https://swipepages.com/blog/12-best-saas-landing-page-examples-of-2026/>
- Dashboards de faturação: resumo de relance (por receber / em atraso) e *drill-down* para o detalhe, como o relatório de antiguidade do Zoho Invoice. <https://www.zoho.com/en-ng/invoice/help/dashboard/index.md>
- Calculadoras gratuitas de juros de mora já existem (ex.: a do UK Small Business Commissioner). Diferenciais possíveis: multa e juros por contrato, saída pronta para colar/WhatsApp e **a mensagem**. <https://www.smallbusinesscommissioner.gov.uk/interest-calculator/>

## Decisões
| Decisão | Porquê |
|---|---|
| Landing com **calculadora gratuita** acima da dobra de conteúdo | Dá valor antes de pedir registo; é o ponto de entrada orgânico mais óbvio (pesquisa "juros de mora") |
| **Sem depoimentos nem logótipos** | Não há clientes. A prova social são dados citados com fonte (Intrum 2026, Eurobarómetro 2025) |
| Preços marcados como **hipótese** | Honestidade: ainda não validados (ver `research.md`) |
| Painel com cartão destacado "Total reclamável hoje" | A pergunta nº 1 do utilizador é "quanto me devem de verdade?" |
| Filtros (Todas / Em atraso / A vencer / Pagas) | Foco no que exige ação |
| Estado com cor **e** texto (+ ponto) | Não depender só da cor (acessibilidade) |
| Ação primária contextual: **Cobrar** se em atraso, **Mensagem** se não | Reduz decisões |
| Estado vazio com **dados de exemplo** | Mostra o valor em 1 clique, sem trabalho |
| Tabela → cartões em ecrãs pequenos | Mobile first sem scroll horizontal |
| Mensagem com **estágios** (cordial → firme → formal), links de WhatsApp e `mailto:` | Tom certo e fluxo até o envio |
| Tema claro/escuro automático, `prefers-reduced-motion`, foco visível, *skip link* | Acessibilidade básica |
| Sem fontes/CDNs externos, sem estilos/scripts inline | CSP estrita, privacidade e velocidade |

## Verificação
Testado com Chromium headless (desktop 1280 px e mobile 390 px): sem scroll horizontal, sem erros de consola, fluxo registo → exemplo → mensagem → prazos rápidos.

## Tipografia e ícones (v2)

- **Poppins** (400/500/600/700, subconjunto latin, `woff2`) servida de `/static/fonts/`: sem CDN, sem rastreamento, compatível com a CSP `default-src 'self'`. Licença SIL OFL 1.1 em `third_party/`.
- **Ícones Lucide** (ISC) num único sprite SVG (`static/icons.svg`) referenciado com `<use>`; os emojis foram removidos da interface. Para atualizar a lista: `python3 scripts/build-icons.py <pasta lucide-static/icons>`.
- Interface em português do Brasil, com valores em R$ e datas `dd/mm/aaaa`.
