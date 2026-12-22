.PHONY: run scan test build check icons

run: ## abre a interface web local
	go run ./cmd/faxina

scan: ## lista o que pode ser liberado, sem apagar nada
	go run ./cmd/faxina scan

test:
	go test -race -count=1 ./...

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/faxina ./cmd/faxina

check: ## o mesmo que a CI
	test -z "$$(gofmt -l .)"
	go vet ./...
	go test -race -count=1 ./...

icons: ## regenera o sprite (precisa do pacote npm lucide-static extraído em $(LUCIDE))
	python3 scripts/build-icons.py $(LUCIDE)
