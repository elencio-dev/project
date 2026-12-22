# Mudanças

## Não lançado

### Adicionado
- O navegador abre sozinho ao iniciar (`--no-browser` desliga).
- A interface mostra os nomes dos containers e imagens que serão removidos.
- Progresso da limpeza, que continua mesmo se a página for recarregada.
- Sobras de limpezas interrompidas aparecem no escaneamento seguinte.
- Caminhos de caches do macOS.

### Alterado
- Containers e imagens do Docker são removidos um a um, só os vistos no escaneamento e que continuam sem uso.
- O total final é o espaço livre medido no disco, ao lado da estimativa.
- O repositório local do Maven deixou de ser oferecido: pode ter artefatos que não dá para baixar de novo.
- "Seguro" exige um lockfile de verdade; `pyproject.toml`, `requirements.txt` e `pom.xml` já não contam.
- `--roots` aceita caminhos relativos, `~` e links simbólicos, e recusa pastas inexistentes.

### Corrigido
- Projetos em `~/dev` não eram encontrados.
- Pacotes de monorepos ativos apareciam como parados.
- `--addr [::1]:0` gerava um link que não abria.
- Ctrl+C interrompia a limpeza no meio de uma pasta e podia fechar o navegador.
- Ao encerrar durante uma limpeza, a página mostra o resultado em vez de um erro com a lista antiga.
- O resultado identifica o projeto de cada `node_modules`, `target` ou `.venv`.
- Falhas parciais eram mostradas como "não apagado".
- Leitura concorrente do resultado durante a limpeza.

### Segurança
- O link passado ao navegador usa um token de uso único, válido por 2 minutos.
