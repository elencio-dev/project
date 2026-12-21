# Arquitetura

```
cmd/faxina            CLI: serve (interface web) e scan (somente leitura)
internal/model        tipos partilhados (Item, Kind, Risk)
internal/sizer        medição de espaço real (blocos, hardlinks, sem seguir symlinks)
internal/catalog      lista fechada de caches conhecidos + IDs estáveis
internal/projects     detecção de node_modules/target/.venv e inatividade do projeto
internal/dockerinfo   leitura de `docker system df` e 3 ações fixas
internal/scanner      orquestra as fontes, mede em paralelo, ordena e totaliza
internal/cleaner      remoção com revalidação (única parte que apaga)
internal/sysinfo      uso dos discos (/ e /mnt/<letra>)
internal/server       HTTP local + interface embutida (HTML/CSS/JS, fontes, ícones)
internal/humanize     formatação de tamanhos
```

Fluxo: `scanner` → itens com ID → `server` guarda no registro → o navegador envia só IDs → `cleaner` revalida e apaga.

## Decisões
| Decisão | Motivo |
|---|---|
| Biblioteca padrão apenas (`go.mod` sem dependências) | Menos superfície de ataque; fácil de auditar uma ferramenta que apaga arquivos |
| `Blocks*512` e dedupe por (dev, inode) | O número mostrado é o espaço que realmente volta; pnpm/npm usam hardlinks |
| Scan assíncrono com polling | Medir ~100 GB leva tempo; a UI mostra progresso e continua responsiva |
| Registro de itens no servidor | O cliente não envia caminhos: não há como pedir para apagar `~/Documentos` |
| `cleaner` separado e com testes de recusa | A parte perigosa fica pequena, isolada e muito testada |
| Interface via `embed` | Um arquivo só para distribuir |

## Limitações conhecidas
- Unix apenas (`syscall.Stat_t`/`Statfs`).
- Não detecta se um cache está em uso agora (reporta o erro da remoção).
- A heurística de "projeto parado" usa marcadores, git e filhos diretos da pasta; edições profundas sem tocar nisso podem passar despercebidas. Por isso o padrão é 30 dias e o diálogo avisa.
- A estimativa do Docker vem do próprio Docker (unidades decimais).
