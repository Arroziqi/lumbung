# Lumbung API — common tasks. Requires Go (see go.mod) and a local PostgreSQL (ADR-0017).
-include .env
export

.PHONY: run build test test-integration vet fmt tidy check

run: ## Run the API (reads .env)
	go run ./cmd/api

build: ## Build the binary into bin/api
	go build -o bin/api ./cmd/api

test: ## Unit tests only (database tests skip)
	TEST_DATABASE_URL= go test ./...

test-integration: ## All tests against TEST_DATABASE_URL
	@test -n "$(TEST_DATABASE_URL)" || (echo "TEST_DATABASE_URL is not set" && exit 1)
	go test -count=1 ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

tidy:
	go mod tidy

check: ## What CI runs: format check, vet, tests
	@test -z "$$(gofmt -l .)" || (gofmt -l . && echo "run make fmt" && exit 1)
	go vet ./...
	go test ./...
