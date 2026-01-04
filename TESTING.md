# Guia de Testes

Este documento descreve como executar e criar testes para o backend.

## Executando Testes

### Executar todos os testes
```bash
go test ./...
```

### Executar testes com verbosidade
```bash
go test -v ./...
```

### Executar testes de um pacote específico
```bash
go test ./internal/domain
```

### Executar testes com cobertura
```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

### Usar o script de cobertura
```bash
./scripts/test-coverage.sh
```

## Estrutura de Testes

Os testes devem seguir a convenção Go:
- Arquivos de teste devem terminar com `_test.go`
- Funções de teste devem começar com `Test`
- Use table-driven tests quando apropriado

## Cobertura Alvo

Meta: **90% de cobertura de código**

### Cobertura Atual

Execute para ver a cobertura atual:
```bash
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

## Criando Novos Testes

### Exemplo de Teste Básico

```go
package domain

import (
    "testing"
)

func TestMyFunction(t *testing.T) {
    tests := []struct {
        name string
        input string
        want string
    }{
        {
            name: "test case 1",
            input: "input1",
            want: "expected1",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := MyFunction(tt.input)
            if got != tt.want {
                t.Errorf("MyFunction() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Testes de Serviços com Mocks

Para testar serviços, você precisará criar mocks dos repositórios. Use interfaces para facilitar o mocking.

## Áreas que Precisam de Testes

### Domain Layer
- [x] domain/folder.go - Métodos básicos
- [x] domain/project.go - Métodos básicos
- [x] domain/errors.go - Tratamento de erros
- [ ] domain/account.go - Métodos de validação
- [ ] domain/document.go - Métodos auxiliares
- [ ] domain/audit_log.go - Métodos auxiliares

### Service Layer
- [ ] service/folder_service.go
- [ ] service/project_service.go
- [ ] service/rule_service.go
- [ ] service/account_service.go
- [ ] service/auth_service.go

### Repository Layer
- [ ] repository/folder_repository.go
- [ ] repository/project_repository.go
- [ ] repository/rule_repository.go

### Handler Layer
- [ ] handlers/folder_handler.go
- [ ] handlers/project_handler.go
- [ ] handlers/rule_handler.go

## Executando Testes em CI/CD

Os testes devem ser executados automaticamente em pipelines CI/CD. Certifique-se de que o ambiente de teste tenha acesso ao banco de dados de teste.

