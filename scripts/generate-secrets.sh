#!/bin/bash

# Script para gerar secrets seguros para produção

echo "🔐 Gerando secrets seguros..."
echo ""

echo "# Adicione estas linhas ao seu .env de produção:"
echo ""
echo "JWT_SECRET=$(openssl rand -hex 32)"
echo "JWT_REFRESH_SECRET=$(openssl rand -hex 32)"
echo "ENCRYPTION_KEY=$(openssl rand -hex 32)"
echo ""
echo "✅ Secrets gerados! Copie e cole no seu .env"

