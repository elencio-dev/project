# PRD — Faxina

## Problema
O notebook do usuário (Windows + WSL2) está com o `C:` a 93% de uso (34 GB livres). Dentro do WSL, o Linux usa 144 GB, dos quais a maior parte é lixo regenerável que se acumula sem aviso: caches de ferramentas (npm 13 GB, pip 4 GB, Trivy 3 GB, Playwright 2 GB…), imagens e containers Docker sem uso (~20 GB), e `node_modules`/`target`/`.venv` de projetos que não são tocados há meses. Limpar à mão exige lembrar de cada comando e arrisca apagar o que não deve.

## Usuário
Pessoa desenvolvedora com vários projetos e ferramentas (Node, Go, Rust, Python, Docker), em WSL2 ou Linux, que quer recuperar espaço **sem medo de quebrar nada**.

## Objetivos
1. Mostrar, em segundos, **onde está o espaço** e **quanto dá para liberar**.
2. Permitir liberar com **segurança verificável**: nada é apagado sem seleção explícita e confirmação; nada fora de uma lista conhecida.
3. Explicar **o que cada item é, o risco e como recuperar**.
4. Rodar **local**, sem enviar nada para a internet.

## Fora de escopo (v1)
- Compactar o VHDX do WSL ou mexer em arquivos do Windows (só informamos o uso do `C:`).
- Limpeza automática/agendada.
- Apagar volumes do Docker (risco de perder dados de bancos).
- Windows nativo (o código usa chamadas Unix).

## Requisitos funcionais
| # | Requisito |
|---|---|
| F1 | Escanear caches conhecidos (catálogo versionado no código) e medir o espaço real (blocos, hardlinks contados uma vez). |
| F2 | Encontrar `node_modules`, `target` (Cargo/Maven) e `.venv`/`venv` de projetos **sem atividade há N dias** (14/30/90/180). |
| F3 | Ler o uso do Docker e oferecer **três** limpezas fixas (build cache, containers parados, imagens sem uso), mostrando os nomes e removendo só o que foi visto no escaneamento. |
| F4 | Mostrar o espaço dos discos (`/` e `C:` no WSL) com alerta quando quase cheios. |
| F5 | Seleção por item, atalho "Selecionar seguros", confirmação modal com lista e aceite explícito. |
| F6 | Resultado com o espaço liberado medido no disco e o erro de cada item que falhou. |
| F7 | CLI `faxina scan` somente-leitura (texto ou JSON). |

## Requisitos não funcionais
Segurança (ver [security.md](security.md)), acessibilidade (WCAG AA, teclado, foco no diálogo), binário único sem CGO, zero dependências Go externas, interface sem CDN e com CSP estrita, testes com `-race`.

## Decisões de produto (tomadas sem consultar o usuário, como pedido)
- **Go + HTML/JS puro**: binário único, fácil de auditar, sem cadeia de build de frontend.
- **Interface web local** em vez de TUI: tabela com seleção, barras e diálogo de confirmação são mais claros para uma ferramenta destrutiva.
- **Lista fechada (allowlist)** de caches em vez de "achar tudo grande": o Faxina nunca sugere apagar algo que não sabe regenerar.
- **Projetos só quando "parados"** e com arquivo-prova (`package.json`, `Cargo.toml`, `pyvenv.cfg`).
- **Docker via CLI**, só com IDs que o próprio Docker informou, sem entrada do usuário.

## Métrica de sucesso
Espaço liberado por execução e zero arquivos do usuário apagados por engano (garantido por testes de regressão).

## Riscos
- Estimativa do Docker inclui imagens com tag que podem não ser recuperáveis (aviso na interface).
- Cache em uso por outro processo no momento da limpeza (a ferramenta reporta erro por item e segue).
