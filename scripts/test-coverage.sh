#!/bin/bash

# Script para executar testes e gerar relatório de cobertura

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${GREEN}🧪 Executando testes com cobertura...${NC}"

# Cria diretório para relatórios se não existir
mkdir -p coverage

# Executa testes com cobertura
echo -e "${YELLOW}Executando testes em todos os pacotes...${NC}"

# Testa o código de produção usando os testes da pasta tests
go test -v -coverprofile=coverage/coverage.out -coverpkg=./internal/service,./internal/domain,./internal/repository,./internal/api/handlers ./internal/tests/...

if [ $? -ne 0 ]; then
    echo -e "${RED}❌ Testes falharam!${NC}"
    exit 1
fi

# Gera relatório HTML
echo -e "${YELLOW}Gerando relatório HTML...${NC}"
go tool cover -html=coverage/coverage.out -o coverage/coverage.html

# Mostra resumo
echo -e "${YELLOW}Resumo de cobertura:${NC}"
go tool cover -func=coverage/coverage.out | tail -1

# Mostra cobertura por pacote
echo -e "\n${YELLOW}Cobertura por pacote:${NC}"
go tool cover -func=coverage/coverage.out | grep -E "^github.com/syncrules/backend" | awk '{print $1 " - " $3}'

echo -e "\n${GREEN}✅ Relatório de cobertura gerado em: coverage/coverage.html${NC}"
