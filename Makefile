# nmea — Run 'make' or 'make help' to see available commands

.DEFAULT_GOAL := help

BIN         := ./bin
GOLANGCI    := $(BIN)/golangci-lint
GOIMPORTS   := $(BIN)/goimports
GOCYCLO     := $(BIN)/gocyclo
GOVULNCHECK := $(BIN)/govulncheck
# Pinned tool versions for reproducible results. The tools are built with the Go toolchain the go
# command selects by default (your local Go, or a newer one if a tool requires it), never an older
# one: golangci-lint fails to load packages if it was built with a Go older than the one in use.
GOLANGCI_LINT_VERSION ?= v2.16.0
GOIMPORTS_VERSION ?= v0.54.0
GOCYCLO_VERSION ?= v0.6.0
GOVULNCHECK_VERSION ?= v1.11.0

RACE ?= 1
# Minimum per-package statement coverage (percent, generated code excluded) for `make cover:check`.
COVER_MIN ?= 95
# Duration of each fuzz target's run for `make fuzz`.
FUZZTIME ?= 30s
OPEN ?= $(shell command -v xdg-open 2>/dev/null || echo "open")

.PHONY: help \
        setup \
        generate \
        test test\:cover cover\:check fuzz crosscheck \
        lint lint\:fix fmt vet cyclo vuln \
        mod\:tidy mod\:verify \
        clean clean\:cache clean\:all \
        versions

#------------------------------------------------------------------------------
# Help
#------------------------------------------------------------------------------

help: ## Show available commands
	@awk '\
		/^#-+$$/ { next } \
		/^# [A-Za-z]/ { section = substr($$0, 3); next } \
		/^[a-zA-Z_:\\-]+:.*## / { \
			gsub(/\\:/, ":", $$0); \
			match($$0, /## /); \
			desc = substr($$0, RSTART + 3); \
			prefix = substr($$0, 1, RSTART - 1); \
			gsub(/: [^:]*$$/, "", prefix); \
			target = prefix; \
			targets[section] = targets[section] sprintf("  \033[36m%-22s\033[0m %s\n", target, desc); \
			order[section] = order[section] ? order[section] : ++count; \
		} \
		END { \
			for (i = 1; i <= count; i++) { \
				for (s in order) { \
					if (order[s] == i) { \
						if (i > 1) printf "\n"; \
						printf "\033[1m%s\033[0m\n", s; \
						printf "%s", targets[s]; \
					} \
				} \
			} \
		}' $(MAKEFILE_LIST)

#------------------------------------------------------------------------------
# Setup
#------------------------------------------------------------------------------

setup: ## Install required Go tools into ./bin (project-local)
	@mkdir -p $(BIN)
	GOBIN=$(abspath $(BIN)) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	GOBIN=$(abspath $(BIN)) go install golang.org/x/tools/cmd/goimports@$(GOIMPORTS_VERSION)
	GOBIN=$(abspath $(BIN)) go install github.com/fzipp/gocyclo/cmd/gocyclo@$(GOCYCLO_VERSION)
	GOBIN=$(abspath $(BIN)) go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
	@echo ""
	@echo "Setup complete: $(GOLANGCI), $(GOIMPORTS), $(GOCYCLO), $(GOVULNCHECK)"
	@echo ""

#------------------------------------------------------------------------------
# Test
#------------------------------------------------------------------------------

test: ## Run all tests (RACE=1 default; RACE=0 to disable -race)
	go test $(if $(filter 1,$(RACE)),-race,) ./...

test\:cover: ## Coverage report; opens HTML unless CI is set (override OPEN=...)
	go test $(if $(filter 1,$(RACE)),-race,) -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -html=coverage.out -o coverage.html
	@if [ -z "$$CI" ]; then $(OPEN) coverage.html; else echo "Wrote coverage.html (CI set, skipping browser)"; fi

cover\:check: ## Fail if any package is below COVER_MIN% coverage (generated code excluded)
	go test $(if $(filter 1,$(RACE)),-race,) -coverprofile=coverage.out -covermode=atomic ./...
	./tools/cover-check.sh coverage.out $(COVER_MIN)

fuzz: ## Run every fuzz target for FUZZTIME each (default 30s)
	@set -e; for pkg in $$(go list ./...); do \
		for target in $$(go test -list '^Fuzz' $$pkg | grep '^Fuzz' || true); do \
			echo "--- $$pkg $$target ($(FUZZTIME))"; \
			go test -run '^$$' -fuzz "^$$target$$" -fuzztime $(FUZZTIME) $$pkg; \
		done; \
	done

crosscheck: ## Compare results with github.com/adrianmo/go-nmea over testdata/corpus
	cd tools/crosscheck && go vet ./... && go test ./... && go run .

#------------------------------------------------------------------------------
# Lint and Format
#------------------------------------------------------------------------------

lint: ## Run golangci-lint (including the tools/crosscheck module)
	@test -x $(GOLANGCI) || (echo "Run 'make setup' to install golangci-lint" && exit 1)
	$(GOLANGCI) run ./...
	cd tools/crosscheck && ../../$(GOLANGCI) run ./...

lint\:fix: ## Run golangci-lint with --fix
	@test -x $(GOLANGCI) || (echo "Run 'make setup' to install golangci-lint" && exit 1)
	$(GOLANGCI) run --fix ./...

fmt: ## Format with goimports (gofmt + import fixes; -l lists changed files, -w writes)
	@test -x $(GOIMPORTS) || (echo "Run 'make setup' to install goimports into ./bin" && exit 1)
	$(GOIMPORTS) -l -w .

vet: ## Run go vet
	go vet ./...

cyclo: ## Run gocyclo; run 'make setup' first
	@test -x $(GOCYCLO) || (echo "Run 'make setup' to install gocyclo" && exit 1)
	$(GOCYCLO) -over 10 .

vuln: ## Run govulncheck; run 'make setup' first
	@test -x $(GOVULNCHECK) || (echo "Run 'make setup' to install govulncheck" && exit 1)
	$(GOVULNCHECK) ./...

#------------------------------------------------------------------------------
# Generate
#------------------------------------------------------------------------------

generate: ## Run go generate ./...
	go generate ./...

#------------------------------------------------------------------------------
# Module
#------------------------------------------------------------------------------

mod\:tidy: ## Run go mod tidy
	go mod tidy

mod\:verify: ## Run go mod verify
	go mod verify

#------------------------------------------------------------------------------
# Clean
#------------------------------------------------------------------------------

clean: ## Remove coverage artifacts
	rm -f coverage.out coverage.html

clean\:cache: ## Clear Go test cache
	go clean -testcache

clean\:all: clean ## Run clean plus remove ./bin (Go tools)
	rm -rf $(BIN)

#------------------------------------------------------------------------------
# Utilities
#------------------------------------------------------------------------------

versions: ## Show Go and required tool versions
	@echo "Go: $$(go version)"
	@if test -x $(GOLANGCI); then $(GOLANGCI) version; else echo "golangci-lint: not installed (run make setup)"; fi
	@if test -x $(GOIMPORTS); then echo "goimports (module metadata):"; go version -m $(GOIMPORTS) 2>&1 | head -4; else echo "goimports: not installed (run make setup)"; fi
	@if test -x $(GOCYCLO); then echo "gocyclo (module metadata):"; go version -m $(GOCYCLO) 2>&1 | head -4; else echo "gocyclo: not installed (run make setup)"; fi
	@if test -x $(GOVULNCHECK); then $(GOVULNCHECK) -version | head -3; else echo "govulncheck: not installed (run make setup)"; fi
