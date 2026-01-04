#!/bin/bash

set -e

echo "🚀 Configurando ambiente Sync Rules Backend..."

# Cores
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Verifica se Docker está instalado
if ! command -v docker &> /dev/null; then
    echo -e "${RED}❌ Docker não está instalado. Por favor, instale o Docker primeiro.${NC}"
    exit 1
fi

# Verifica se Docker Compose está instalado
if ! command -v docker-compose &> /dev/null; then
    echo -e "${RED}❌ Docker Compose não está instalado. Por favor, instale o Docker Compose primeiro.${NC}"
    exit 1
fi

# Cria arquivo .env se não existir
if [ ! -f .env ]; then
    echo -e "${YELLOW}📝 Criando arquivo .env...${NC}"
    cp .env.example .env
    echo -e "${GREEN}✓ Arquivo .env criado. Configure as variáveis necessárias antes de continuar.${NC}"
    echo -e "${YELLOW}⚠️  IMPORTANTE: Edite o arquivo .env e configure pelo menos:${NC}"
    echo -e "   - JWT_SECRET (mínimo 32 caracteres)"
    echo -e "   - JWT_REFRESH_SECRET (mínimo 32 caracteres)"
    echo -e "   - ENCRYPTION_KEY (mínimo 32 caracteres)"
    echo -e "   - GOOGLE_CLIENT_ID e GOOGLE_CLIENT_SECRET (para autenticação Google)"
    read -p "Pressione Enter após configurar o .env..."
fi

# Sobe containers
echo -e "${GREEN}🐳 Subindo containers Docker (PostgreSQL e Redis)...${NC}"
docker-compose up -d postgres redis

# Aguarda PostgreSQL estar pronto
echo -e "${YELLOW}⏳ Aguardando PostgreSQL estar pronto...${NC}"
for i in {1..30}; do
    if docker-compose exec -T postgres pg_isready -U postgres &> /dev/null; then
        echo -e "${GREEN}✓ PostgreSQL está pronto!${NC}"
        break
    fi
    if [ $i -eq 30 ]; then
        echo -e "${RED}❌ Timeout aguardando PostgreSQL${NC}"
        exit 1
    fi
    sleep 1
done

# Aguarda Redis estar pronto
echo -e "${YELLOW}⏳ Aguardando Redis estar pronto...${NC}"
for i in {1..30}; do
    if docker-compose exec -T redis redis-cli ping &> /dev/null; then
        echo -e "${GREEN}✓ Redis está pronto!${NC}"
        break
    fi
    if [ $i -eq 30 ]; then
        echo -e "${RED}❌ Timeout aguardando Redis${NC}"
        exit 1
    fi
    sleep 1
done

# Cria banco de dados se não existir
echo -e "${GREEN}📦 Criando banco de dados...${NC}"
docker-compose exec -T postgres psql -U postgres -c "CREATE DATABASE syncrules;" 2>/dev/null || echo -e "${YELLOW}⚠️  Banco de dados já existe${NC}"

# Executa migration consolidada
echo -e "${GREEN}📊 Executando migration consolidada...${NC}"
cat migrations/001_complete_schema.sql | docker-compose exec -T postgres psql -U postgres -d syncrules || echo -e "${YELLOW}⚠️  Migration pode já estar aplicada${NC}"
echo -e "${GREEN}✓ Migration executada!${NC}"

# Instala dependências Go
echo -e "${GREEN}📥 Instalando dependências Go...${NC}"
go mod download
go mod tidy

echo -e "${GREEN}✅ Setup completo!${NC}"
echo -e "${YELLOW}Para iniciar a aplicação, execute:${NC}"
echo -e "   ${GREEN}make run${NC}          (executa localmente com Go)"
echo -e "   ${GREEN}make run-docker${NC}   (executa no Docker)"
echo ""
echo -e "${YELLOW}Ou use:${NC}"
echo -e "   ${GREEN}make dev${NC}          (modo desenvolvimento local)"
echo -e "   ${GREEN}make dev-docker${NC}    (modo desenvolvimento Docker)"

