# Guia de uso

1. `go run ./cmd/faxina` abre o navegador sozinho no link `http://127.0.0.1:PORTA/?t=TOKEN` (no WSL, usa o navegador do Windows via `wslview` ou `rundll32.exe`). Se não abrir, ou com `--no-browser`, copie o link impresso no terminal; no WSL2 o `localhost` é compartilhado com o Windows.
2. Escolha "Projetos parados há" e clique em **Escanear**.
3. Marque itens ou use **Selecionar seguros**. A barra inferior mostra quanto você vai liberar.
4. **Liberar espaço…** abre a confirmação. Marque o aceite e confirme.
5. Acompanhe o progresso. No fim, veja quanto o espaço livre aumentou de fato, a estimativa e eventuais erros por item.

Ctrl+C no terminal encerra; se houver uma limpeza em andamento, o Faxina termina só o item atual. "Em parte" significa que algo foi apagado, mas não tudo: escaneie de novo para ver a sobra.

`faxina scan [--days 30] [--roots DIR,DIR] [--json]` faz só a listagem, sem apagar. As pastas de `--roots` podem ser relativas, começar por `~` ou ser links simbólicos.

## Riscos
- **Seguro**: a ferramenta recria o mesmo conteúdo sozinha; pode precisar de internet. Em projetos, exige um lockfile.
- **Atenção**: recria, mas precisa de internet/tempo ou pode perder algo local (ex.: containers parados, imagens construídas só na sua máquina, navegadores do Playwright).

## O que NÃO é tocado
Seus arquivos, `package.json`/código dos projetos, volumes do Docker, o repositório local do Maven (`~/.m2/repository`, que pode ter artefatos instalados à mão), qualquer coisa fora da lista.

## Espaço do Windows
No WSL, apagar arquivos libera espaço dentro do disco virtual; o `C:` só melhora quando o VHDX encolhe. Se não mudar, feche o WSL (`wsl --shutdown`) e consulte a documentação do WSL sobre compactação do VHDX.
