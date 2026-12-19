# Contribuir

## Fluxo Git
- `main` é sempre estável e só recebe alterações por **pull request** com **squash merge**.
- Branches curtas: `feat/…`, `fix/…`, `docs/…`, `chore/…`.
- Commits no estilo [Conventional Commits](https://www.conventionalcommits.org/) (`feat(web): …`, `fix(store): …`).
- Cada PR deve ter testes e passar `make check`.

## Verificações locais
```bash
make check   # gofmt, go vet, testes com -race
```

## Regras do projeto
- Dinheiro sempre em centavos inteiros; nunca `float`.
- Consultas SQL parametrizadas e filtradas por `user_id`.
- Sem JavaScript inline (CSP estrita); sem dependências novas sem justificação.
