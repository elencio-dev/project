---
name: verify
description: Verificar o Faxina a correr de verdade (CLI, interface e limpeza) sem tocar nos arquivos nem no Docker do usuário.
---

O Faxina apaga arquivos. Nunca o conduza com o HOME ou o Docker reais.

## Preparar
- `go build -o <tmp>/faxina ./cmd/faxina`
- HOME descartável em `<tmp>/home`: projetos com `package.json` e `node_modules` acima de 256 KiB, com mtime de há 200 dias em toda a árvore (senão contam como ativos).
- **Trocar o HOME não isola o Docker.** Ponha no início do `PATH` um `docker` falso que responda a `system df`, `container ls`, `container inspect` e `image ls`, e registre o resto num arquivo.
- Ponha também um `wslview` falso (`xdg-open` fora do WSL) que grave o link recebido: evita abrir o navegador do usuário e mostra o ticket.

## Conduzir
- CLI: `faxina scan --roots …` não apaga nada.
- Interface: Playwright com um Chromium headless; o link do terminal vale sempre, o do navegador só uma vez.
- Ctrl+C real: `script -qec <tmp>/faxina /dev/null` e escrever `\x03` no stdin.
- Falha parcial sem root: `unshare -rm`, montar um tmpfs dentro de `node_modules` e correr o Faxina ali.

## Fluxos que valem a pena
- Mudar containers, imagens ou arquivos do projeto entre o escaneamento e a confirmação.
- Ctrl+C durante um item lento (`builder prune` falso com `sleep`), com outro item na fila.
- No fim, listar os arquivos que restaram no HOME descartável.
