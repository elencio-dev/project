# Arquitetura

```
cmd/faxina            CLI: serve (interface web) e scan (somente leitura)
internal/model        tipos partilhados (Item, Kind, Risk)
internal/sizer        medição de espaço real (blocos, hardlinks, sem seguir symlinks)
internal/catalog      lista fechada de caches conhecidos + IDs estáveis
internal/projects     detecção de node_modules/target/.venv e inatividade do projeto
internal/dockerinfo   uso do Docker e 3 limpezas fixas, por ID visto no escaneamento
internal/trash        nomes das pastas em remoção (sobras reconhecíveis)
internal/scanner      orquestra as fontes, mede em paralelo, ordena e totaliza
internal/cleaner      remoção com revalidação (única parte que apaga)
internal/sysinfo      uso dos discos (/ e /mnt/<letra>)
internal/server       HTTP local + interface embutida (HTML/CSS/JS, fontes, ícones)
internal/humanize     formatação de tamanhos
```

Fluxo: `scanner` → itens com ID → `server` guarda no registro → o navegador envia só IDs → `cleaner` revalida, renomeia a pasta e só então apaga.

## Decisões
| Decisão | Motivo |
|---|---|
| Biblioteca padrão apenas (`go.mod` sem dependências) | Menos superfície de ataque; fácil de auditar uma ferramenta que apaga arquivos |
| `Blocks*512`; arquivo com hardlinks só conta se todos os links estão na pasta | Apagar um link não libera nada enquanto houver outro (store do pnpm) |
| Escaneamento e limpeza assíncronos, com polling | Podem levar minutos; a UI mostra progresso e sobrevive a um recarregamento |
| Renomear antes de apagar | Uma interrupção nunca deixa um `node_modules` ou `.venv` pela metade; a sobra volta a ser listada |
| Espaço liberado medido no disco | A estimativa pode falhar; o total final é a diferença real de espaço livre |
| Ctrl+C espera o item atual | Os itens seguintes não são tocados; um segundo Ctrl+C força a saída |
| Registro de itens no servidor | O cliente não envia caminhos: não há como pedir para apagar `~/Documentos` |
| `cleaner` separado e com testes de recusa | A parte perigosa fica pequena, isolada e muito testada |
| Interface via `embed` | Um arquivo só para distribuir |

## Limitações conhecidas
- Unix apenas (`syscall.Stat_t`/`Statfs`).
- Não detecta se um cache está em uso agora (reporta o erro da remoção).
- A heurística de "projeto parado" usa os arquivos do projeto (até 20 mil; pastas ocultas internas não contam) e o git do repositório, inclusive o da raiz de um monorepo. Um `.git` no próprio HOME é ignorado.
- Outros programas usando o disco durante a limpeza afetam o espaço liberado medido. Com o Docker Desktop, cujo disco é separado, a liberação pode não aparecer.
- A estimativa do Docker vem do próprio Docker (unidades decimais).
