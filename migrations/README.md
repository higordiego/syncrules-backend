# Database Migrations

## Migration Consolidada

Todas as migrations foram consolidadas em uma única migration: `001_complete_schema.sql`

Esta migration inclui todo o schema do banco de dados, consolidando as migrations anteriores:
- 001_initial_schema.sql
- 002_audit_logs.sql (removida - audit_logs foi dropado)
- 003_accounts_and_projects.sql
- 004_invites.sql
- 005_group_accounts.sql
- 006_folders_rules_dragdrop.sql
- 007_relax_folder_ownership.sql
- 008_folder_project_shares.sql
- 009_remove_inheritance_mode.sql
- 010_drop_audit_logs.sql
- 011_mcp_key_projects.sql
- 012_enforce_account_scoped_uniqueness.sql

## Resetar Banco de Dados

Para resetar o banco de dados e aplicar a migration consolidada:

```bash
./scripts/reset-database.sh
```

Este script:
1. Encerra todas as conexões ativas
2. Deleta o banco de dados existente
3. Cria um novo banco de dados
4. Aplica a migration consolidada

## Estrutura do Banco

O banco de dados contém **21 tabelas**:

1. **users** - Usuários do sistema
2. **accounts** - Organizações/Contas
3. **account_members** - Membros das organizações
4. **projects** - Projetos dentro das organizações
5. **project_permissions** - Permissões de projetos
6. **folders** - Pastas (account-level e project-level)
7. **folder_permissions** - Permissões de pastas
8. **folder_project_shares** - Compartilhamento de pastas com projetos
9. **rules** - Regras (arquivos de contexto)
10. **groups** - Grupos de usuários
11. **group_members** - Membros dos grupos
12. **group_accounts** - Associação de grupos com organizações
13. **invites** - Convites para organizações e grupos
14. **mcp_keys** - Chaves MCP
15. **mcp_key_projects** - Associação de chaves MCP com projetos
16. **activities** - Log de atividades
17. **ide_connections** - Conexões com IDEs
18. **mcp_settings** - Configurações MCP
19. **usage_stats** - Estatísticas de uso
20. **plan_limits** - Limites dos planos
21. **documents** - Documentos (legado)

## Verificação

Para verificar se o banco está funcionando corretamente:

```bash
docker-compose exec postgres psql -U postgres -d syncrules -c "\dt"
```

