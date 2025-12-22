#!/bin/bash

set -e

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${GREEN}🔍 Verificando build da aplicação...${NC}"

# Verifica se Go está instalado
if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ Go não está instalado${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Go está instalado: $(go version)${NC}"

# Limpa build anterior
echo -e "${YELLOW}🧹 Limpando build anterior...${NC}"
rm -rf bin/

# Instala dependências
echo -e "${GREEN}📥 Instalando dependências...${NC}"
go mod download
go mod tidy

# Verifica sintaxe
echo -e "${GREEN}🔍 Verificando sintaxe...${NC}"
go vet ./... || echo -e "${YELLOW}⚠️  Alguns warnings encontrados${NC}"

# Formata código
echo -e "${GREEN}📝 Formatando código...${NC}"
go fmt ./...

# Compila
echo -e "${GREEN}🔨 Compilando aplicação...${NC}"
if go build -o bin/api cmd/api/main.go; then
    echo -e "${GREEN}✅ Build bem-sucedido!${NC}"
    
    # Verifica se o binário foi criado
    if [ -f bin/api ]; then
        SIZE=$(ls -lh bin/api | awk '{print $5}')
        echo -e "${GREEN}✓ Binário criado: bin/api (${SIZE})${NC}"
        
        # Testa se o binário é executável
        if [ -x bin/api ]; then
            echo -e "${GREEN}✓ Binário é executável${NC}"
        else
            echo -e "${YELLOW}⚠️  Binário não é executável${NC}"
        fi
        
        echo -e "${GREEN}✅ Verificação completa!${NC}"
        exit 0
    else
        echo -e "${RED}❌ Binário não foi criado${NC}"
        exit 1
    fi
else
    echo -e "${RED}❌ Build falhou${NC}"
    exit 1
fi

