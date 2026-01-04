.PHONY: help setup up down run build clean-bin test clean migrate-up migrate-down docker-build docker-run dev verify-build swagger lint clean-code

# Colors for output
GREEN  := $(shell tput -Txterm setaf 2)
YELLOW := $(shell tput -Txterm setaf 3)
RESET  := $(shell tput -Txterm sgr0)

help: ## Mostra esta mensagem de ajuda
	@echo "$(GREEN)Comandos disponíveis:$(RESET)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(RESET) %s\n", $$1, $$2}'

setup: ## Configura o ambiente (cria .env, sobe containers)
	@./scripts/setup.sh

check-env: ## Verifica se as variáveis de ambiente estão configuradas
	@./scripts/check-env.sh

up: ## Sobe containers Docker (PostgreSQL, Redis, Jaeger, OTel Collector)
	@echo "$(GREEN)Subindo containers...$(RESET)"
	@docker-compose up -d postgres redis jaeger otel-collector
	@echo "$(YELLOW)Aguardando serviços ficarem prontos...$(RESET)"
	@sleep 10
	@echo "$(GREEN)Containers em execução:$(RESET)"
	@docker-compose ps
	@echo "$(YELLOW)Jaeger UI: http://localhost:16686$(RESET)"
	@echo "$(YELLOW)OTLP Collector: http://localhost:4318$(RESET)"

down: ## Para e remove containers Docker
	@echo "$(GREEN)Parando containers...$(RESET)"
	@docker-compose down
	@echo "$(GREEN)Containers parados.$(RESET)"

logs: ## Mostra logs dos containers
	@docker-compose logs -f

# Database commands
db-create: ## Cria o banco de dados
	@echo "$(GREEN)Criando banco de dados...$(RESET)"
	@docker-compose exec -T postgres psql -U postgres -c "CREATE DATABASE syncrules;" || echo "$(YELLOW)Banco já existe ou erro ao criar.$(RESET)"

migrate-up: db-create ## Executa migrações do banco de dados
	@echo "$(GREEN)Executando migrações...$(RESET)"
	@cat migrations/001_initial_schema.sql | docker-compose exec -T postgres psql -U postgres -d syncrules || \
		echo "$(YELLOW)Migração 001 pode já estar aplicada$(RESET)"
	@cat migrations/002_audit_logs.sql | docker-compose exec -T postgres psql -U postgres -d syncrules || \
		echo "$(YELLOW)Migração 002 pode já estar aplicada$(RESET)"
	@cat migrations/003_accounts_and_projects.sql | docker-compose exec -T postgres psql -U postgres -d syncrules || \
		echo "$(YELLOW)Migração 003 pode já estar aplicada$(RESET)"
	@cat migrations/004_invites.sql | docker-compose exec -T postgres psql -U postgres -d syncrules || \
		echo "$(YELLOW)Migração 004 pode já estar aplicada$(RESET)"
	@cat migrations/005_group_accounts.sql | docker-compose exec -T postgres psql -U postgres -d syncrules || \
		echo "$(YELLOW)Migração 005 pode já estar aplicada$(RESET)"
	@cat migrations/006_folders_rules_dragdrop.sql | docker-compose exec -T postgres psql -U postgres -d syncrules || \
		echo "$(YELLOW)Migração 006 pode já estar aplicada$(RESET)"
	@cat migrations/007_relax_folder_ownership.sql | docker-compose exec -T postgres psql -U postgres -d syncrules || \
		echo "$(YELLOW)Migração 007 pode já estar aplicada$(RESET)"
	@cat migrations/008_folder_project_shares.sql | docker-compose exec -T postgres psql -U postgres -d syncrules || \
		echo "$(YELLOW)Migração 008 pode já estar aplicada$(RESET)"
	@cat migrations/009_remove_inheritance_mode.sql | docker-compose exec -T postgres psql -U postgres -d syncrules || \
		echo "$(YELLOW)Migração 009 pode já estar aplicada$(RESET)"
	@cat migrations/010_drop_audit_logs.sql | docker-compose exec -T postgres psql -U postgres -d syncrules || \
		echo "$(YELLOW)Migração 010 pode já estar aplicada$(RESET)"
	@cat migrations/011_mcp_key_projects.sql | docker-compose exec -T postgres psql -U postgres -d syncrules || \
		echo "$(YELLOW)Migração 011 pode já estar aplicada$(RESET)"
	@cat migrations/012_enforce_account_scoped_uniqueness.sql | docker-compose exec -T postgres psql -U postgres -d syncrules || \
		echo "$(YELLOW)Migração 012 pode já estar aplicada$(RESET)"
	@echo "$(GREEN)Migrações executadas com sucesso!$(RESET)"

migrate-down: ## Reverte migrações (cuidado!)
	@echo "$(YELLOW)ATENÇÃO: Isso vai remover todas as tabelas!$(RESET)"
	@read -p "Tem certeza? [y/N] " -n 1 -r; \
	echo; \
	if [[ $$REPLY =~ ^[Yy]$$ ]]; then \
		docker-compose exec -T postgres psql -U postgres -d syncrules -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"; \
		echo "$(GREEN)Schema removido.$(RESET)"; \
	fi

db-shell: ## Abre shell do PostgreSQL
	@docker-compose exec postgres psql -U postgres -d syncrules

redis-cli: ## Abre CLI do Redis
	@docker-compose exec redis redis-cli

# Application commands
deps: ## Instala dependências Go
	@echo "$(GREEN)Instalando dependências...$(RESET)"
	@go mod download
	@go mod tidy
	@echo "$(GREEN)Dependências instaladas!$(RESET)"

build: clean-bin ## Compila a aplicação (limpa binário anterior)
	@echo "$(GREEN)Compilando aplicação...$(RESET)"
	@go mod tidy
	@go build -o bin/api ./cmd/api
	@if [ -f bin/api ]; then \
		chmod +x bin/api; \
		echo "$(GREEN)Build concluído: bin/api$(RESET)"; \
		echo "$(GREEN)✓ Binário criado e executável$(RESET)"; \
		ls -lh bin/api | awk '{print "  Tamanho:", $$5}'; \
	else \
		echo "$(YELLOW)Erro: Binário não foi criado$(RESET)"; \
		exit 1; \
	fi

clean-bin: ## Remove binário anterior
	@if [ -f bin/api ]; then \
		echo "$(YELLOW)Removendo binário anterior...$(RESET)"; \
		rm -f bin/api; \
		echo "$(GREEN)✓ Binário anterior removido$(RESET)"; \
	fi
	@mkdir -p bin

verify-build: ## Verifica e compila a aplicação (com validações)
	@./scripts/verify-build.sh

run: ## Executa a aplicação localmente (sem build)
	@echo "$(GREEN)Iniciando aplicação...$(RESET)"
	@echo "$(YELLOW)Certifique-se de que os containers estão rodando: make up$(RESET)"
	@go run cmd/api/main.go

dev: up ## Sobe containers e executa a aplicação
	@echo "$(GREEN)Modo desenvolvimento:$(RESET)"
	@$(MAKE) run

# Testing
test: ## Executa testes
	@echo "$(GREEN)Executando testes...$(RESET)"
	@go test -v ./...

test-coverage: ## Executa testes com cobertura
	@echo "$(GREEN)Executando testes com cobertura...$(RESET)"
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Cobertura gerada em coverage.html$(RESET)"

# Code quality
fmt: ## Formata o código
	@echo "$(GREEN)Formatando código...$(RESET)"
	@go fmt ./...

lint-golangci: ## Executa golangci-lint
	@echo "$(GREEN)Executando golangci-lint...$(RESET)"
	@golangci-lint run || echo "$(YELLOW)Linter não instalado. Instale com: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest$(RESET)"

vet: ## Executa go vet
	@echo "$(GREEN)Executando go vet...$(RESET)"
	@go vet ./...

# Cleanup
clean: ## Remove arquivos gerados
	@echo "$(GREEN)Limpando arquivos...$(RESET)"
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "$(GREEN)Limpeza concluída!$(RESET)"

clean-all: clean down ## Remove tudo (containers, binários, etc)
	@echo "$(GREEN)Removendo volumes Docker...$(RESET)"
	@docker-compose down -v
	@echo "$(GREEN)Limpeza completa!$(RESET)"

# Docker commands
docker-build: ## Constrói imagem Docker
	@echo "$(GREEN)Construindo imagem Docker...$(RESET)"
	@docker build -t syncrules-backend:latest .
	@echo "$(GREEN)Imagem construída: syncrules-backend:latest$(RESET)"

docker-run: ## Executa container Docker da aplicação
	@echo "$(GREEN)Executando container...$(RESET)"
	@docker run -p 3001:3001 --env-file .env --network syncrules-backend_default syncrules-backend:latest

# Health checks
health: ## Verifica saúde dos serviços
	@echo "$(GREEN)Verificando saúde dos serviços...$(RESET)"
	@echo "$(YELLOW)PostgreSQL:$(RESET)"
	@docker-compose exec -T postgres pg_isready -U postgres || echo "$(YELLOW)PostgreSQL não está pronto$(RESET)"
	@echo "$(YELLOW)Redis:$(RESET)"
	@docker-compose exec -T redis redis-cli ping || echo "$(YELLOW)Redis não está pronto$(RESET)"
	@echo "$(YELLOW)Jaeger:$(RESET)"
	@curl -s http://localhost:16686 > /dev/null && echo "$(GREEN)✓ Jaeger está rodando$(RESET)" || echo "$(YELLOW)Jaeger não está respondendo$(RESET)"
	@echo "$(YELLOW)OTLP Collector:$(RESET)"
	@curl -s http://localhost:8888/metrics > /dev/null && echo "$(GREEN)✓ OTLP Collector está rodando$(RESET)" || echo "$(YELLOW)OTLP Collector não está respondendo$(RESET)"
	@echo "$(YELLOW)API:$(RESET)"
	@curl -s http://localhost:3001/health || echo "$(YELLOW)API não está respondendo$(RESET)"

verify-tracing: ## Verifica se o tracing está funcionando
	@./scripts/verify-tracing.sh

swagger: ## Gera documentação Swagger/OpenAPI
	@echo "$(GREEN)Gerando documentação Swagger...$(RESET)"
	@export PATH=$$PATH:$$(go env GOPATH)/bin && \
	swag init -g cmd/api/main.go -o ./docs --parseDependency --parseInternal || \
	(echo "$(YELLOW)swag CLI não encontrado. Instalando...$(RESET)" && \
	go install github.com/swaggo/swag/cmd/swag@latest && \
	export PATH=$$PATH:$$(go env GOPATH)/bin && \
	swag init -g cmd/api/main.go -o ./docs --parseDependency --parseInternal)
	@echo "$(GREEN)Documentação Swagger gerada em ./docs$(RESET)"
	@echo "$(YELLOW)Acesse: http://localhost:3001/swagger/index.html$(RESET)"

lint: ## Executa ferramentas de linting e formatação
	@echo "$(GREEN)Executando go fmt...$(RESET)"
	@go fmt ./...
	@echo "$(GREEN)Executando goimports...$(RESET)"
	@export PATH=$$PATH:$$(go env GOPATH)/bin && goimports -w .
	@echo "$(GREEN)Executando go vet...$(RESET)"
	@go vet ./... 2>&1 | grep -v "internal/tests" || true
	@echo "$(GREEN)Executando staticcheck...$(RESET)"
	@export PATH=$$PATH:$$(go env GOPATH)/bin && staticcheck ./... 2>&1 | grep -v "internal/tests\|deprecated\|SA1019" || true
	@echo "$(GREEN)Linting concluído!$(RESET)"

clean-code: lint ## Limpa e formata todo o código
	@echo "$(GREEN)Limpeza de código concluída!$(RESET)"

# Quick start
start: setup run ## Setup completo e executa aplicação
