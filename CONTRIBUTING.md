# Contribuir

- Branches `feat/…`, `fix/…`, `docs/…`; commits no estilo Conventional Commits; PR pequeno com testes.
- `make check` (gofmt, vet, testes com `-race`) precisa passar; a CI roda o mesmo e o `govulncheck`.
- **Qualquer código que apague arquivos** deve vir com testes de recusa (symlink, caminho protegido, item desconhecido).
- Novo cache conhecido: adicione uma `Rule` em `internal/catalog` (só diretórios que a ferramenta recria sozinha).
- Ícones: `make icons LUCIDE=<pasta lucide-static/package/icons>` e commit do `icons.svg`.
