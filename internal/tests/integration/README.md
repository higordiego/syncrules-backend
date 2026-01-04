# Testes de Integração

Este diretório contém testes de integração end-to-end para todos os endpoints da API, validando contra a especificação Swagger.

## Estrutura

- `test_helper.go` - Helpers para setup/teardown, criação de tokens JWT, e asserções
- `groups_test.go` - Testes para endpoints de grupos
- `projects_test.go` - Testes para endpoints de projetos
- `*_test.go` - Outros arquivos de teste por domínio

## Configuração

### Variáveis de Ambiente

Os testes usam as seguintes variáveis de ambiente (com valores padrão):

- `TEST_DATABASE_URL` - URL do banco de dados de teste (padrão: `postgres://postgres:postgres@localhost:5432/syncrules_test?sslmode=disable`)
- `TEST_REDIS_URL` - URL do Redis de teste (padrão: `redis://localhost:6379/1`)

### Pré-requisitos

1. Banco de dados PostgreSQL de teste configurado
2. Redis de teste (opcional, os testes continuam se não estiver disponível)
3. Migrações aplicadas no banco de teste

## Executando os Testes

### Executar todos os testes de integração

```bash
go test ./internal/tests/integration/... -v
```

### Executar um arquivo específico

```bash
go test ./internal/tests/integration/groups_test.go -v
```

### Executar um teste específico

```bash
go test ./internal/tests/integration/... -run TestGroupsEndpoints -v
```

### Com cobertura

```bash
go test ./internal/tests/integration/... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

## Estrutura dos Testes

Cada arquivo de teste segue o padrão:

1. **Setup**: `SetupTestApp(t)` - Inicializa aplicação, banco, usuário e account de teste
2. **Testes**: Cada teste valida um endpoint específico conforme Swagger
3. **Teardown**: `TeardownTestApp(t)` - Limpa recursos de teste

## Validações

Os testes validam:

- ✅ Status codes conforme Swagger
- ✅ Estrutura de resposta (success/error)
- ✅ Campos obrigatórios na resposta
- ✅ Validação de entrada (400 Bad Request)
- ✅ Autenticação (401 Unauthorized)
- ✅ Autorização (403 Forbidden)
- ✅ Recursos não encontrados (404 Not Found)
- ✅ Multi-tenancy (accountId isolation)

## Exemplo de Teste

```go
func TestGroupsEndpoints(t *testing.T) {
    ta := SetupTestApp(t)
    defer TeardownTestApp(t)

    t.Run("POST /api/v1/groups - Create group", func(t *testing.T) {
        reqBody := map[string]interface{}{
            "name":        "Test Group",
            "description": "Test group description",
        }

        recorder, err := ta.MakeRequest("POST", "/api/v1/groups", reqBody, true)
        if err != nil {
            t.Fatalf("Failed to make request: %v", err)
        }

        AssertResponseStatus(t, recorder, 201)
        AssertResponseSuccess(t, recorder)
    })
}
```

## Cobertura de Endpoints

Os testes cobrem todos os endpoints documentados no Swagger:

- ✅ `/groups` - POST, GET
- ✅ `/groups/{id}` - GET, PUT, DELETE
- ✅ `/projects` - POST, GET
- ✅ `/projects/{id}` - GET, PUT, DELETE
- ⏳ Outros endpoints (em desenvolvimento)

## Notas

- Os testes criam dados reais no banco de teste
- Cada teste limpa seus próprios dados após execução
- O setup cria um usuário e account de teste reutilizáveis
- Tokens JWT são gerados automaticamente para requisições autenticadas

