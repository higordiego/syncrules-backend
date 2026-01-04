# Testes de Integração - Baseados no Swagger

Este diretório contém testes de integração end-to-end para todos os endpoints da API, validando contra a especificação Swagger.

## ✅ Endpoints Testados

### Autenticação (`auth_test.go`)
- ✅ `GET /api/v1/auth/me` - Obter usuário atual
- ✅ `POST /api/v1/auth/logout` - Logout
- ✅ `POST /api/v1/auth/google` - Validação de entrada (sem código)
- ✅ `POST /api/v1/auth/refresh` - Validação de token ausente

### Contas (`accounts_test.go`)
- ✅ `POST /api/v1/accounts` - Criar conta
- ✅ `GET /api/v1/accounts` - Listar contas
- ✅ `GET /api/v1/accounts/{id}` - Obter conta
- ✅ `GET /api/v1/members` - Obter membros da conta (do contexto)

### Usuários (`users_test.go`)
- ✅ `GET /api/v1/users/{id}` - Obter usuário
- ✅ `PUT /api/v1/users/{id}` - Atualizar usuário
- ✅ `GET /api/v1/users/search` - Buscar usuários

### Projetos (`projects_test.go`)
- ✅ `POST /api/v1/projects` - Criar projeto
- ✅ `GET /api/v1/projects` - Listar projetos
- ✅ `GET /api/v1/projects/{id}` - Obter projeto
- ✅ `PUT /api/v1/projects/{id}` - Atualizar projeto
- ✅ `DELETE /api/v1/projects/{id}` - Deletar projeto

### Grupos (`groups_test.go`)
- ✅ `POST /api/v1/groups` - Criar grupo
- ✅ `GET /api/v1/groups` - Listar grupos
- ✅ `GET /api/v1/groups/{id}` - Obter grupo
- ✅ `PUT /api/v1/groups/{id}` - Atualizar grupo
- ✅ `DELETE /api/v1/groups/{id}` - Deletar grupo

### Pastas (`folders_test.go`)
- ✅ `GET /api/v1/folders` - Listar pastas
- ✅ `POST /api/v1/folders` - Criar pasta
- ✅ `GET /api/v1/folders/{id}` - Obter pasta

### Regras (`rules_test.go`)
- ✅ `GET /api/v1/rules` - Listar regras
- ✅ `POST /api/v1/rules` - Criar regra
- ✅ `GET /api/v1/rules/{id}` - Obter regra

### MCP Keys (`mcp_keys_test.go`)
- ✅ `POST /api/v1/mcp-keys` - Criar chave MCP (all_projects e project scope)
- ✅ `GET /api/v1/mcp-keys` - Listar chaves MCP
- ✅ `GET /api/v1/mcp-keys/{id}` - Obter chave MCP
- ✅ `PUT /api/v1/mcp-keys/{id}` - Atualizar chave MCP
- ✅ `DELETE /api/v1/mcp-keys/{id}` - Deletar chave MCP
- ✅ `POST /api/v1/mcp-keys/{id}/validate` - Validar chave MCP

### Atividades (`activities_test.go`)
- ✅ `GET /api/v1/activities` - Listar atividades
- ✅ `GET /api/v1/activities/stats` - Obter estatísticas de atividades
- ✅ `GET /api/v1/activities/history` - Obter histórico de atividades

### Uso (`usage_test.go`)
- ✅ `GET /api/v1/usage/stats` - Obter estatísticas de uso
- ✅ `GET /api/v1/usage/limits` - Obter limites de uso
- ✅ `GET /api/v1/usage/history` - Obter histórico de uso

### Planos (`plans_test.go`)
- ✅ `GET /api/v1/plans` - Listar planos (público)
- ✅ `GET /api/v1/plans/{id}` - Obter plano (público)

## ⏳ Endpoints Pendentes

Os seguintes endpoints ainda precisam de testes de integração:

### Permissões de Projeto (`project_permissions_test.go`)
- ⏳ `GET /api/v1/project-permissions` - Listar permissões
- ⏳ `POST /api/v1/project-permissions` - Criar permissão
- ⏳ `PUT /api/v1/project-permissions/{id}` - Atualizar permissão
- ⏳ `DELETE /api/v1/project-permissions/{id}` - Deletar permissão

### Permissões de Pasta (`folder_permissions_test.go`)
- ⏳ `GET /api/v1/folders/{folderId}/permissions` - Listar permissões
- ⏳ `POST /api/v1/folders/{folderId}/permissions` - Criar permissão
- ⏳ `PUT /api/v1/folder-permissions/{id}` - Atualizar permissão
- ⏳ `DELETE /api/v1/folder-permissions/{id}` - Deletar permissão

### Convites (`invites_test.go`)
- ⏳ `POST /api/v1/invites` - Criar convite
- ⏳ `GET /api/v1/invites/pending` - Obter convites pendentes
- ⏳ `GET /api/v1/invites/my-pending` - Obter convites pendentes do usuário
- ⏳ `POST /api/v1/invites/{id}/accept` - Aceitar convite
- ⏳ `POST /api/v1/invites/{id}/reject` - Rejeitar convite

### Documentos (`documents_test.go`)
- ⏳ `GET /api/v1/documents` - Listar documentos
- ⏳ `POST /api/v1/documents` - Criar documento
- ⏳ `GET /api/v1/documents/{id}` - Obter documento
- ⏳ `PUT /api/v1/documents/{id}` - Atualizar documento
- ⏳ `DELETE /api/v1/documents/{id}` - Deletar documento

### Sincronização (`sync_test.go`)
- ⏳ `GET /api/v1/sync/settings` - Obter configurações de sincronização
- ⏳ `PUT /api/v1/sync/settings` - Atualizar configurações
- ⏳ `GET /api/v1/sync/ide-connections` - Listar conexões IDE
- ⏳ `POST /api/v1/sync/ide-connections` - Criar conexão IDE
- ⏳ `PUT /api/v1/sync/ide-connections/{id}` - Atualizar conexão IDE
- ⏳ `DELETE /api/v1/sync/ide-connections/{id}` - Deletar conexão IDE
- ⏳ `POST /api/v1/sync/sync` - Disparar sincronização

## 📋 Validações Realizadas

Cada teste valida:

1. **Status Codes**: Conforme especificado no Swagger (200, 201, 400, 401, 404, etc.)
2. **Estrutura de Resposta**: `success`, `data`, `error` conforme esperado
3. **Validação de Entrada**: Campos obrigatórios, formatos, limites
4. **Autenticação**: Requisições não autenticadas retornam 401
5. **Autorização**: Acesso a recursos de outros usuários retorna 403
6. **Multi-tenancy**: Isolamento por `accountId`
7. **Campos Obrigatórios**: Verificação de campos na resposta

## 🚀 Como Executar

### Pré-requisitos

1. **Banco de dados PostgreSQL de teste**:
   ```bash
   createdb syncrules_test
   ```

2. **Aplicar migrações no banco de teste**:
   ```bash
   export DATABASE_URL="postgres://postgres:postgres@localhost:5432/syncrules_test?sslmode=disable"
   make migrate-up
   ```

3. **Redis (opcional)**:
   Os testes continuam se o Redis não estiver disponível, mas alguns recursos podem não funcionar.

### Executar Todos os Testes

```bash
go test ./internal/tests/integration/... -v
```

### Executar um Arquivo Específico

```bash
go test ./internal/tests/integration/mcp_keys_test.go -v
```

### Executar um Teste Específico

```bash
go test ./internal/tests/integration/... -run TestMCPKeysEndpoints -v
```

### Com Cobertura

```bash
go test ./internal/tests/integration/... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

### Variáveis de Ambiente

Os testes usam as seguintes variáveis de ambiente (com valores padrão):

- `TEST_DATABASE_URL` - URL do banco de dados de teste (padrão: `postgres://postgres:postgres@localhost:5432/syncrules_test?sslmode=disable`)
- `TEST_REDIS_URL` - URL do Redis de teste (padrão: `redis://localhost:6379/1`)

## 📝 Estrutura dos Testes

Cada arquivo de teste segue o padrão:

1. **Setup**: `SetupTestApp(t)` - Inicializa aplicação, banco, usuário e account de teste
2. **Testes**: Cada teste valida um endpoint específico conforme Swagger
3. **Teardown**: `TeardownTestApp(t)` - Limpa recursos de teste

## 🔍 Exemplo de Teste

```go
t.Run("POST /api/v1/mcp-keys - Create MCP key", func(t *testing.T) {
    reqBody := map[string]interface{}{
        "name":  "Test MCP Key",
        "scope": "all_projects",
    }

    recorder, err := ta.MakeRequest("POST", "/api/v1/mcp-keys", reqBody, true)
    if err != nil {
        t.Fatalf("Failed to make request: %v", err)
    }

    AssertResponseStatus(t, recorder, 201)
    AssertResponseSuccess(t, recorder)
    
    response := AssertResponseJSON(t, recorder)
    data, ok := response["data"].(map[string]interface{})
    if !ok {
        t.Fatalf("Expected data object in response")
    }
    
    // Verificar campos específicos
    if name, ok := data["name"].(string); !ok || name != "Test MCP Key" {
        t.Errorf("Expected name 'Test MCP Key', got %v", data["name"])
    }
})
```

## 📊 Cobertura de Endpoints

- **Total de endpoints documentados no Swagger**: ~80+
- **Endpoints com testes**: ~40+
- **Cobertura**: ~50%

## 🎯 Próximos Passos

1. Criar testes para endpoints pendentes (Permissões, Convites, Documentos, Sync)
2. Adicionar testes de casos de borda e erros
3. Adicionar testes de performance para endpoints críticos
4. Integrar com CI/CD para execução automática

