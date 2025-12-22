#!/bin/bash

# Script para verificar se todas as variáveis de ambiente necessárias estão configuradas

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

if [ ! -f .env ]; then
    echo -e "${RED}❌ Arquivo .env não encontrado!${NC}"
    echo -e "${YELLOW}Execute: cp .env.example .env${NC}"
    exit 1
fi

source .env

ERRORS=0

check_var() {
    local var_name=$1
    local var_value=${!var_name}
    
    if [ -z "$var_value" ]; then
        echo -e "${RED}❌ $var_name não está definido${NC}"
        ERRORS=$((ERRORS + 1))
    else
        echo -e "${GREEN}✓ $var_name está definido${NC}"
    fi
}

check_length() {
    local var_name=$1
    local min_length=$2
    local var_value=${!var_name}
    
    if [ ${#var_value} -lt $min_length ]; then
        echo -e "${RED}❌ $var_name deve ter pelo menos $min_length caracteres${NC}"
        ERRORS=$((ERRORS + 1))
    fi
}

echo "🔍 Verificando variáveis de ambiente..."

# Variáveis obrigatórias
check_var "DATABASE_URL"
check_var "JWT_SECRET"
check_var "JWT_REFRESH_SECRET"
check_var "ENCRYPTION_KEY"

# Verificar comprimento mínimo
check_length "JWT_SECRET" 32
check_length "JWT_REFRESH_SECRET" 32
check_length "ENCRYPTION_KEY" 32

# Variáveis opcionais (mas recomendadas)
if [ -z "$GOOGLE_CLIENT_ID" ]; then
    echo -e "${YELLOW}⚠️  GOOGLE_CLIENT_ID não está definido (opcional para desenvolvimento)${NC}"
fi

if [ -z "$GOOGLE_CLIENT_SECRET" ]; then
    echo -e "${YELLOW}⚠️  GOOGLE_CLIENT_SECRET não está definido (opcional para desenvolvimento)${NC}"
fi

if [ $ERRORS -eq 0 ]; then
    echo -e "${GREEN}✅ Todas as variáveis obrigatórias estão configuradas!${NC}"
    exit 0
else
    echo -e "${RED}❌ Encontrados $ERRORS erro(s). Corrija antes de continuar.${NC}"
    exit 1
fi

