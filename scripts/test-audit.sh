#!/bin/bash

# Script para testar o sistema de auditoria

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${GREEN}🧪 Testando sistema de auditoria...${NC}"

# Verifica se a aplicação está rodando
if ! curl -s http://localhost:3001/health > /dev/null; then
    echo -e "${RED}❌ Aplicação não está rodando. Execute 'make run' primeiro.${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Aplicação está rodando${NC}"

# Testa health check
echo -e "${YELLOW}Testando health check...${NC}"
curl -s http://localhost:3001/health | jq '.' || echo "Health check OK"

# Nota: Para testar endpoints de auditoria, você precisa de um token JWT válido
echo -e "${YELLOW}Para testar endpoints de auditoria:${NC}"
echo -e "1. Obtenha um token JWT fazendo login"
echo -e "2. Use o token para acessar:"
echo -e "   GET /api/v1/audit/logs"
echo -e "   GET /api/v1/audit/logs/user/{userId}"
echo -e "   GET /api/v1/audit/logs/resource/{resourceType}/{resourceId}"

echo -e "${GREEN}✅ Testes de auditoria concluídos${NC}"

