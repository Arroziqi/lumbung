# Lumbung API — common tasks. Requires Go (see go.mod) and a local PostgreSQL (ADR-0017).
-include .env
export

.PHONY: run migrate build test test-integration vet fmt tidy check lint cover vuln sqlc module perf fuzz

run: ## Run the API (reads .env; applies pending migrations first)
	go run ./cmd/api

migrate: ## Apply pending migrations and exit
	go run ./cmd/api migrate

module: ## Scaffold a module from the template: make module name=household
	@test -n "$(name)" || (echo "usage: make module name=<module>" && exit 1)
	@test ! -e internal/modules/$(name) || (echo "internal/modules/$(name) already exists" && exit 1)
	cp -R internal/modules/_template internal/modules/$(name)
	grep -rl __module__ internal/modules/$(name) | xargs perl -pi -e 's/__module__/$(name)/g'
	@echo "Created internal/modules/$(name). Next: register it in internal/bootstrap/modules.go and fill README.md."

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

lint: ## golangci-lint (config: .golangci.yml)
	golangci-lint run ./...

cover: ## Tests with coverage + gates of testing strategy §8 (needs TEST_DATABASE_URL)
	@test -n "$(TEST_DATABASE_URL)" || (echo "TEST_DATABASE_URL is not set" && exit 1)
	go test -count=1 -coverpkg=./... -coverprofile=cover.out ./...
	./scripts/coverage-gate.sh cover.out

sqlc: ## Regenerate sqlc code from queries and migrations
	sqlc generate

perf: ## NFR-01 (10k transactions: p95 of dashboard, monthly report and record), NFR-12 (chat reply), SRS-PRS-007 (parse 50 lines) and SRS-IMP-010 (1 000-row import preview) timing checks (needs TEST_DATABASE_URL; PERF_FACTOR loosens the limits)
	@test -n "$(TEST_DATABASE_URL)" || (echo "TEST_DATABASE_URL is not set" && exit 1)
	PERF=1 go test -count=1 -run 'TestPerf_NFR01|TestPerf_NFR12|TestParser_Performance50Lines|TestImport_Performance1000Rows' -v ./internal/bootstrap/ ./internal/modules/capture/internal/domain/parser/ ./internal/modules/capture/

# Fuzz targets of the untrusted-input readers (ADR-0028 decision 5). Go fuzzes one target
# per run; FUZZTIME bounds each (CI: 30s). Interesting inputs found are minimized for at
# most 5s so the time bound holds.
FUZZTIME ?= 30s
FUZZ = go test -run '^$$' -fuzztime $(FUZZTIME) -fuzzminimizetime 5s
fuzz: ## Run each fuzz target for FUZZTIME (default 30s)
	$(FUZZ) -fuzz '^FuzzRead$$' ./internal/modules/capture/internal/adapters/xlsx
	$(FUZZ) -fuzz '^FuzzReadCSV$$' ./internal/modules/capture/internal/adapters/delimited

vuln: ## Known-vulnerability scan (same pinned version as CI)
	go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 ./...

check: ## Quick local check: format, vet, tests (CI also runs lint, cover, vuln)
	@test -z "$$(gofmt -l .)" || (gofmt -l . && echo "run make fmt" && exit 1)
	go vet ./...
	go test ./...
