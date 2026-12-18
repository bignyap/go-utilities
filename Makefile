######################
# Help
######################
help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-25s\033[0m %s\n", $$1, $$2}'

######################
# Testing
######################
test: ## Run tests
	go test -v ./...

vet: ## Run go vet
	go vet ./...

######################
# Security
######################
govulncheck: ## Run Go vulnerability check
	@echo "🔎 Running govulncheck..."
	@command -v govulncheck >/dev/null 2>&1 || go install golang.org/x/vuln/cmd/govulncheck@latest
	govulncheck ./...

######################
# Dependencies
######################
mod-tidy: ## Tidy go modules
	go mod tidy

##@ Security

.PHONY: security security-secrets security-vuln security-sast

security: security-secrets security-vuln security-sast ## Run all local security checks

security-secrets: ## Run Gitleaks secret scan (local binary or Docker fallback)
	@if command -v gitleaks >/dev/null 2>&1; then \
		gitleaks detect --source=. --no-banner; \
	else \
		docker run --rm -v "$$PWD:/path" zricethezav/gitleaks:latest detect --source="/path" --no-banner; \
	fi

security-vuln: ## Run govulncheck vulnerability scan
	@if command -v govulncheck >/dev/null 2>&1; then \
		govulncheck ./...; \
	else \
		go run golang.org/x/vuln/cmd/govulncheck@latest ./...; \
	fi

security-sast: ## Run gosec Go SAST scan (local binary or Docker fallback)
	@if command -v gosec >/dev/null 2>&1; then \
		gosec -severity medium ./...; \
	else \
		docker run --rm -v "$$PWD:/src" -w /src securego/gosec:latest -severity medium ./...; \
	fi
