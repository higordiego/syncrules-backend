# Sync Rules Backend

Backend API para o aplicativo Sync Rules, desenvolvido em Go seguindo Clean Architecture.

## Estrutura do Projeto

```
syncrules-backend/
├── cmd/
│   └── api/
│       └── main.go              # Entry point da aplicação
├── internal/
│   ├── api/
│   │   ├── handlers/           # HTTP handlers
│   │   └── middleware/          # Middleware (auth, logging, etc)
│   ├── config/                  # Configuração
│   ├── database/               # Conexões de banco de dados
│   ├── domain/                  # Modelos de domínio
│   ├── repository/              # Interfaces e implementações de repositórios
│   └── service/                 # Lógica de negócio
├── migrations/                  # Migrações SQL
└── go.mod                       # Dependências Go
```

## Arquitetura

O projeto segue os princípios de **Clean Architecture**:

- **Domain**: Modelos de domínio e regras de negócio puras
- **Repository**: Abstração de acesso a dados
- **Service**: Lógica de negócio e casos de uso
- **API/Handlers**: Camada de apresentação HTTP

## Requisitos

- Go 1.21+
- PostgreSQL 14+
- Redis (opcional, para cache)

## Configuração

Crie um arquivo `.env` na raiz do projeto:

```bash
# Server
PORT=3001
ENVIRONMENT=development
API_URL=http://localhost:3001

# Database
DATABASE_URL=postgresql://user:password@localhost:5432/syncrules?sslmode=disable

# Redis
REDIS_URL=redis://localhost:6379

# Authentication
JWT_SECRET=your-secret-key-here
JWT_REFRESH_SECRET=your-refresh-secret-here
JWT_EXPIRATION=60
JWT_REFRESH_EXPIRATION=7

# Google OAuth
GOOGLE_CLIENT_ID=your-google-client-id
GOOGLE_CLIENT_SECRET=your-google-client-secret
GOOGLE_REDIRECT_URL=http://localhost:3000/auth/callback

# File Storage (AWS S3)
AWS_REGION=us-east-1
AWS_ACCESS_KEY_ID=your-aws-key
AWS_SECRET_ACCESS_KEY=your-aws-secret
AWS_S3_BUCKET=your-bucket-name
ENABLE_FILE_STORAGE=false

# Encryption
ENCRYPTION_KEY=your-encryption-key-32-chars-minimum

# Observability
JAEGER_URL=http://localhost:14268/api/traces
LOG_LEVEL=info
```

## Instalação

1. Clone o repositório
2. Instale as dependências:
```bash
go mod download
```

3. Execute as migrações:
```bash
psql -U postgres -d syncrules -f migrations/001_initial_schema.sql
```

4. Execute a aplicação:
```bash
go run cmd/api/main.go
```

## Endpoints da API

### Autenticação
- `POST /api/v1/auth/google` - Autenticação com Google OAuth
- `POST /api/v1/auth/refresh` - Atualizar token
- `POST /api/v1/auth/logout` - Logout
- `GET /api/v1/auth/me` - Obter usuário atual

### Usuários
- `GET /api/v1/users/:id` - Obter usuário
- `PUT /api/v1/users/:id` - Atualizar usuário
- `DELETE /api/v1/users/:id` - Deletar usuário

### Documentos
- `GET /api/v1/documents` - Listar documentos
- `GET /api/v1/documents/:id` - Obter documento
- `POST /api/v1/documents` - Criar documento
- `PUT /api/v1/documents/:id` - Atualizar documento
- `DELETE /api/v1/documents/:id` - Deletar documento
- `GET /api/v1/documents/:id/path` - Obter caminho do documento
- `POST /api/v1/documents/:id/move` - Mover documento
- `GET /api/v1/documents/search` - Buscar documentos

### MCP Keys
- `GET /api/v1/mcp-keys` - Listar chaves
- `GET /api/v1/mcp-keys/:id` - Obter chave
- `POST /api/v1/mcp-keys` - Criar chave
- `PUT /api/v1/mcp-keys/:id` - Atualizar chave
- `DELETE /api/v1/mcp-keys/:id` - Deletar chave
- `POST /api/v1/mcp-keys/:id/validate` - Validar chave

### Atividades
- `GET /api/v1/activities` - Listar atividades
- `GET /api/v1/activities/stats` - Obter estatísticas
- `GET /api/v1/activities/history` - Obter histórico

### Sync
- `GET /api/v1/sync/settings` - Obter configurações
- `PUT /api/v1/sync/settings` - Atualizar configurações
- `GET /api/v1/sync/ide-connections` - Listar conexões IDE
- `POST /api/v1/sync/ide-connections` - Criar conexão IDE
- `PUT /api/v1/sync/ide-connections/:id` - Atualizar conexão IDE
- `DELETE /api/v1/sync/ide-connections/:id` - Deletar conexão IDE
- `POST /api/v1/sync/sync` - Disparar sincronização

### Uso
- `GET /api/v1/usage/stats` - Obter estatísticas de uso
- `GET /api/v1/usage/limits` - Obter limites do plano
- `GET /api/v1/usage/history` - Obter histórico de uso

### Planos
- `GET /api/v1/plans` - Listar planos
- `GET /api/v1/plans/:id` - Obter plano
- `POST /api/v1/plans/:id/subscribe` - Assinar plano

## Desenvolvimento

### Executar testes
```bash
go test ./...
```

### Formatar código
```bash
go fmt ./...
```

### Verificar lint
```bash
golangci-lint run
```

## Observabilidade

O projeto está configurado para usar OpenTelemetry com Jaeger para tracing distribuído.

## Segurança

- Todas as chaves MCP são criptografadas usando AES-256-GCM
- JWT tokens para autenticação
- Validação de entrada em todos os endpoints
- Rate limiting por plano
- Verificação de propriedade de recursos em todas as operações

## Licença

MIT




IDEIAS:

Preciso saber se as regras estão sendo integradas, e quantas vezes foram consultadas e atribuida na ide do desenvolvedor..

Preciso remover a parte do sync da IDE ali do dashboard, seria bom colocar as métricas.

Tem que criar um projeto para a conta e com isso esse projeto segue, como tb
pode usar uma configuração herdada assim pode ser uma para varios projetos, assim
copiando os config das filas para esse projeto assim duplicando e tudo que tiver como base o sync volta.

O cliente pod eescolher se uma pasta vai ser sync ou não assim garantindo não retrabalho de imoportação de pasta, assim asegurando que por exemplo na tabela
de configuração do projeto ele pode herdar outros sync pai da conta master uma consta de espelho para garantir a cofiguração,.

Cada projeto tem seu ciclo de pasta ou sync de uma pasta padrão compartilhada, 

precisa fazer isso no fluxo de frontend.