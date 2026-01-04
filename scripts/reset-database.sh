#!/bin/bash

# Script para resetar o banco de dados e aplicar a migration consolidada

set -e

echo "🔌 Encerrando conexões ativas..."
docker-compose exec -T postgres psql -U postgres -c "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = 'syncrules' AND pid <> pg_backend_pid();" || true

echo "🗑️  Deletando banco de dados existente..."
docker-compose exec -T postgres psql -U postgres -c "DROP DATABASE IF EXISTS syncrules;" || echo "Banco não existe ou não foi possível deletar"

echo "📦 Criando novo banco de dados..."
docker-compose exec -T postgres psql -U postgres -c "CREATE DATABASE syncrules;"

echo "📊 Aplicando migration consolidada..."
docker-compose exec -T postgres psql -U postgres -d syncrules < migrations/001_complete_schema.sql

echo "✅ Banco de dados resetado e migration aplicada com sucesso!"

