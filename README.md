# JobMatch

Plataforma open-source de recrutamento técnico que inverte o fluxo tradicional de contratação. Candidatos centralizam seu perfil uma única vez; o sistema executa triagem automatizada e habilita uma dinâmica de match entre candidatos e empresas.

---

## Stack

| Camada | Tecnologia |
|---|---|
| Backend | Go 1.24 + Gin |
| Frontend | Next.js 15 + React 19 + TypeScript |
| Banco de dados | PostgreSQL 16 |
| Mensageria | NATS JetStream |
| Cache / Índices | Redis 7 |
| Object Storage | MinIO (S3-compatible) |
| Identity Provider | Keycloak 26 |
| E-mail (dev) | Mailpit |
| Migrations | Flyway 10 |

---

## Estrutura do Monorepo

```
job-match/
├── backend/                    # API Go (Gin + Clean Architecture modular)
│   ├── cmd/server/             # Entrypoint
│   ├── internal/
│   │   ├── config/             # Carregamento de variáveis de ambiente
│   │   ├── infra/              # Clientes de infraestrutura
│   │   │   ├── database/       # PostgreSQL (GORM)
│   │   │   ├── cache/          # Redis
│   │   │   ├── messaging/      # NATS JetStream
│   │   │   ├── storage/        # MinIO
│   │   │   └── identity/       # Keycloak Admin API
│   │   ├── module/             # Módulos de domínio
│   │   │   └── user/
│   │   │       ├── domain/     # Entidade + regras
│   │   │       ├── handler/    # HTTP (Gin)
│   │   │       ├── service/    # Casos de uso
│   │   │       └── repository/ # Interface + implementação GORM
│   │   └── router/             # Montagem de rotas e injeção de dependências
│   └── pkg/
│       └── customerrors/       # Erros RFC 7807
├── frontend/                   # Next.js App Router
│   └── src/
│       ├── app/                # Rotas (layout, pages, providers)
│       ├── styles/             # Design tokens (CSS Custom Properties)
│       └── services/           # Funções de integração com a API
├── migrations/                 # Flyway SQL (convenção Vx__descricao.sql)
├── infra/keycloak/             # Realm export para setup inicial
├── .context/                   # Tech Specs e especificações funcionais
├── docker-compose.yml          # Todos os serviços de infraestrutura
├── go.work                     # Go workspace (monorepo)
├── Makefile                    # Comandos de desenvolvimento
└── .env.example                # Variáveis de ambiente necessárias
```

---

## Arquitetura do Backend

O backend segue uma **arquitetura modular por domínio**, inspirada em Clean Architecture:

- **Handler** — recebe e valida o request HTTP, chama o Service.
- **Service** — orquestra os casos de uso; não conhece HTTP nem banco diretamente.
- **Repository** — encapsula o acesso ao banco via GORM com suporte a transações.
- **Domain** — entidade pura, sem dependências externas.
- **Infra** — clientes de Postgres, Redis, NATS, MinIO e Keycloak inicializados no `main.go` e injetados via `router.Deps`.

Erros seguem o padrão **RFC 7807** (`application/problem+json`) via `pkg/customerrors`.

---

## Fluxo de Registro (primeira feature implementada)

```
POST /api/v1/auth/register (multipart/form-data)
  │
  ├─ Handler valida campos + tamanho do avatar
  │
  ├─ Service.Execute()
  │   ├─ 1. Keycloak.CreateUser() → retorna keycloakID
  │   ├─ 2. db.Transaction()
  │   │       ├─ MinIO.UploadAvatar() → converte para AVIF (TODO: govips)
  │   │       └─ repo.Create(user com UUIDv7)
  │   └─ 3. Se tx falhar → Keycloak.DeleteUser() (rollback de compensação)
  │
  └─ 201 Created { id, email, email_verified, avatar_url }
```

---

## Setup Local

**Pré-requisitos:** Docker, Docker Compose, Go 1.24+, Node.js 22+

```bash
# 1. Copiar variáveis de ambiente
cp .env.example .env

# 2. Subir infraestrutura + rodar migrations
make setup

# 3. Backend (outro terminal)
make dev-backend

# 4. Frontend (outro terminal)
make dev-frontend
```

### URLs dos serviços

| Serviço | URL |
|---|---|
| API Backend | http://localhost:3000 |
| Frontend | http://localhost:3001 |
| Keycloak Admin | http://localhost:8080 |
| MinIO Console | http://localhost:9001 |
| Mailpit UI | http://localhost:8025 |
| NATS Monitor | http://localhost:8222 |

---

## Migrations

Convenção Flyway: `Vx__descricao_com_underscores.sql`

```bash
make migrate        # aplica migrations pendentes
make migrate-info   # lista status de cada migration
make migrate-repair # corrige checksums corrompidos
```

---

## Convenções do Projeto

- **Erros HTTP** sempre em formato RFC 7807 (`application/problem+json`)
- **IDs** gerados como **UUIDv7** no backend (ordenáveis por tempo)
- **Avatares** armazenados em AVIF no MinIO (menor tamanho, melhor qualidade)
- **Schema PostgreSQL:** `project-manager` (todos os objetos dentro deste schema)
- **Variáveis de ambiente** carregadas via Viper (`.env` + variáveis do SO)
- **Design tokens** SCSS em `frontend/src/styles/_tokens.scss` — nenhum valor hardcoded nos componentes

---

## Módulos Planejados

- `user` — cadastro, perfil público, histórico profissional por períodos
- `job` — vagas com critérios de filtro automatizado
- `match` — funil de triagem + dinâmica de interesse mútuo
- `notification` — fila NATS para e-mails e eventos em tempo real
- `github-sync` — sincronização de projetos via GitHub API
