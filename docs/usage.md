# Guia de uso

1. `go run ./cmd/faxina` imprime um link como `http://127.0.0.1:PORTA/?t=TOKEN`. Abra-o no navegador do Windows ou do Linux (no WSL2, o `localhost` é compartilhado).
2. Escolha "Projetos parados há" e clique em **Escanear**.
3. Marque itens ou use **Selecionar seguros**. A barra inferior mostra quanto você vai liberar.
4. **Liberar espaço…** abre a confirmação. Marque o aceite e confirme.
5. No fim, veja o total liberado e eventuais erros por item.

`faxina scan [--days 30] [--roots DIR,DIR] [--json]` faz só a listagem, sem apagar.

## Riscos
- **Seguro**: a ferramenta recria sozinha, sem rede.
- **Atenção**: recria, mas precisa de internet/tempo ou pode perder algo local (ex.: containers parados, imagens construídas só na sua máquina, navegadores do Playwright).

## O que NÃO é tocado
Seus arquivos, `package.json`/código dos projetos, volumes do Docker, qualquer coisa fora da lista.

## Espaço do Windows
No WSL, apagar arquivos libera espaço dentro do disco virtual; o `C:` só melhora quando o VHDX encolhe. Se não mudar, feche o WSL (`wsl --shutdown`) e consulte a documentação do WSL sobre compactação do VHDX.
