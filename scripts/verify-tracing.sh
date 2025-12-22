#!/bin/bash

# Script para verificar se o tracing está funcionando corretamente

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${GREEN}🔍 Verificando configuração de tracing...${NC}"

# Verificar se Jaeger está rodando
if ! curl -s http://localhost:16686 > /dev/null 2>&1; then
    echo -e "${RED}❌ Jaeger não está rodando${NC}"
    echo -e "${YELLOW}Execute: docker-compose up -d jaeger${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Jaeger está rodando${NC}"

# Verificar se Collector está rodando
if ! curl -s http://localhost:8888/metrics > /dev/null 2>&1; then
    echo -e "${RED}❌ OpenTelemetry Collector não está rodando${NC}"
    echo -e "${YELLOW}Execute: docker-compose up -d otel-collector${NC}"
    exit 1
fi
echo -e "${GREEN}✓ OpenTelemetry Collector está rodando${NC}"

# Verificar se API está rodando
if ! curl -s http://localhost:3001/health > /dev/null 2>&1; then
    echo -e "${YELLOW}⚠️  API não está rodando${NC}"
    echo -e "${YELLOW}Execute: make run${NC}"
else
    echo -e "${GREEN}✓ API está rodando${NC}"
    
    # Fazer uma requisição para gerar trace
    echo -e "${YELLOW}Fazendo requisição de teste...${NC}"
    curl -s http://localhost:3001/health > /dev/null
    echo -e "${GREEN}✓ Requisição enviada${NC}"
fi

echo ""
echo -e "${GREEN}✅ Verificação completa!${NC}"
echo ""
echo -e "${YELLOW}Próximos passos:${NC}"
echo -e "1. Acesse Jaeger UI: ${GREEN}http://localhost:16686${NC}"
echo -e "2. Selecione serviço: ${GREEN}syncrules-backend${NC}"
echo -e "3. Clique em 'Find Traces'"
echo -e "4. Você deve ver traces das requisições HTTP"

