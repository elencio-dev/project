# Segurança

Uma ferramenta que apaga arquivos precisa ser difícil de enganar. Modelo de ameaça: **outra página no seu navegador, ou outro programa local, tentando acionar o Faxina**; e **erros do próprio programa** apagando o que não devia.

## Contra apagar o que não deve
- **Lista fechada**: caches só são apagados se o caminho for exatamente o de uma regra do catálogo (`catalog.Rules`).
- **Artefatos de projeto** só se: nome em `{node_modules, target, .venv, venv}`; arquivo-prova ao lado (`package.json`, `Cargo.toml`/`pom.xml`, `pyvenv.cfg`); dentro das raízes escaneadas; **sem atividade recente, reconferido na hora de apagar**.
- Recusa: caminho relativo ou não normalizado, `/`, o HOME, caminhos rasos, **links simbólicos**, itens fora do registro.
- O cliente **só envia IDs**; caminhos nunca chegam do navegador.
- Docker: `builder prune` para o build cache; containers e imagens são removidos um a um (`container rm`, `image rm`, sem forçar), só os vistos no escaneamento e que continuam parados ou sem uso; **volumes nunca**.
- A pasta é renomeada antes de ser apagada. Sobras só são aceitas com o nome exato gerado pelo Faxina e dentro das pastas conhecidas.
- Remoção sem lixeira: por isso a confirmação modal exige um aceite explícito.

## Contra acesso indevido
- Escuta apenas em loopback (a CLI recusa outros endereços) e confere o cabeçalho `Host` (contra DNS rebinding).
- Token aleatório na URL do terminal → cookie `HttpOnly`, `SameSite=Strict`.
- O link passado ao navegador aparece nos argumentos do processo, visíveis a outros usuários. Por isso leva um token diferente, que vale uma vez e por 2 minutos. Resta uma janela curta: quem o usar antes do seu navegador entra, e você vê "link já usado". Em máquinas compartilhadas, prefira `--no-browser`.
- Token CSRF em todo POST, mais `http.CrossOriginProtection`.
- CSP estrita (`default-src 'self'`, sem script/estilo inline), `X-Frame-Options: DENY`, `no-store`.
- Dados do disco entram na página por `textContent` (um teste proíbe `innerHTML` e similares).
- Corpo de requisição limitado a 1 MiB.

## Testes que garantem isso
`internal/cleaner` (recusa de caminhos protegidos/symlinks/projetos ativos/ids falsos), `internal/server` (sem token, host estranho, sem CSRF, origem cruzada, reuso de ID, cabeçalhos), `internal/dockerinfo` (só o que foi escaneado, volumes nunca), `internal/projects` (provas e symlinks).

## Fora do modelo
Um processo malicioso rodando como o seu usuário já pode apagar seus arquivos diretamente; o Faxina não tenta impedir isso. Para reportar, veja [SECURITY.md](../SECURITY.md).
