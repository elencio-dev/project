.PHONY: run test test-js site check build docker

run:
	DEVIDO_SECURE_COOKIES=false go run ./cmd/devido

test:
	go test -race -count=1 ./...

test-js:
	node --test internal/web/static/calc.test.js

site:
	APP_URL=$(APP_URL) scripts/build-site.sh

check: test-js
	@test -z "$$(gofmt -l .)" || (gofmt -l . && echo "gofmt: ficheiros por formatar" && exit 1)
	go vet ./...
	go test -race -count=1 ./...

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/devido ./cmd/devido

docker:
	docker build -t devido .
