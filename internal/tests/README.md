# Estrutura de Testes

Esta pasta contém todos os testes do projeto, organizados de forma profissional e separada do código de produção.

## Estrutura

```
internal/tests/
├── service/          # Testes dos serviços (package service)
├── repository/       # Testes dos repositórios (package repository)
├── domain/           # Testes do domínio (package domain)
├── handlers/         # Testes dos handlers (package handlers)
└── mocks/            # Mocks compartilhados (package mocks)
```

## Convenções

1. **Nomenclatura**: Todos os arquivos de teste devem terminar com `_test.go`
2. **Packages**: Os testes devem estar no mesmo package do código que testam
3. **Estrutura**: Use table-driven tests quando apropriado
4. **Cobertura**: Meta de 90% de cobertura de código

## Executando Testes

```bash
# Todos os testes
go test ./internal/tests/...

# Testes de um pacote específico
go test ./internal/tests/service

# Com cobertura
go test -coverprofile=coverage.out ./internal/tests/...
go tool cover -html=coverage.out -o coverage.html
```

## Mocks

Os mocks estão em `internal/tests/mocks/` e são compartilhados entre todos os testes.

