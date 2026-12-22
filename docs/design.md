# Design e UX

Sistema definido com a skill **ui-ux-pro-max** (padrão *app shell*, dados densos, estilo escuro OLED) e ajustado para uma ferramenta destrutiva.

| Elemento | Decisão |
|---|---|
| Tema | Escuro por padrão; claro automático por `prefers-color-scheme` |
| Cor | Verde = espaço liberado/seguro · Âmbar = atenção · **Vermelho só para ações destrutivas** |
| Tipografia | IBM Plex Sans (texto) + JetBrains Mono (números, caminhos), servidas localmente |
| Ícones | Lucide em sprite SVG local (sem emoji) |
| Layout | Discos no topo, KPIs, abas por tipo, tabela com barra de tamanho; barra de ação fixa |
| Confirmação | `<dialog>` nativo (foco preso, Esc fecha), lista dos itens, destaque dos de "atenção", aceite obrigatório, botão **Cancelar** com foco inicial |
| Mobile | Tabela vira cartões; sem rolagem horizontal |
| Acessibilidade | Rótulos em todos os controles, `aria-live` no progresso, alvos ≥ 44 px, contraste AA, `prefers-reduced-motion` |

Verificado com Chromium (1280 px e 390 px) em tema escuro e claro, sem erros de console.
