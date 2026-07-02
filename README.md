# JobMatch

Plataforma open-source de recrutamento técnico que inverte o fluxo tradicional de contratação. Candidatos centralizam seu perfil uma única vez; o sistema executa triagem automatizada e habilita uma dinâmica de match entre candidatos e empresas.

> **Repositório:** https://github.com/Roliveira96/job-match

---

## 💼 Sobre este projeto (Portfólio)

Este projeto é um **exemplo prático que podemos utilizar no dia a dia** e nasceu com o objetivo de **mostrar meu trabalho para a comunidade**. Ele funciona como um **portfólio em monorepo das minhas habilidades**, demonstrando de ponta a ponta a construção de um sistema distribuído real:

- **Docker & Docker Compose** — toda a infraestrutura sobe com um único comando;
- **NATS JetStream** — mensageria baseada em eventos (uma espécie de Kafka), usada para processamento assíncrono e notificações do funil de match;
- **MinIO** — object storage compatível com S3 para avatares e arquivos;
- **Redis** — cache de alta performance e índices de busca;
- **PostgreSQL, Keycloak, Flyway, Mailpit** e várias outras peças de um ecossistema de produção;
- **Backend em Go** (Gin + Clean Architecture modular) e **Frontend em Next.js 15** (React 19 + TypeScript).

> ⚡ **Desenvolvido com auxílio de IA:** usando IA como par de programação, este projeto ficou pronto em **menos de 2 dias** — da modelagem do banco ao funil de match completo funcionando.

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

## Fluxo do Funil de Match

```
Empresa publica vaga (POST /api/v1/company/jobs/:id/publish)
  │
  ├─ Fase 1 — Triagem automatizada (prematch)
  │    Varredura em lote: tempo líquido de cada candidato × critérios da vaga.
  │    Score ≥ 50% dos critérios → entra no funil como `prematched`.
  │
  ├─ Fase 2 — Interesse mútuo (TinderJob)
  │    Empresa avalia a fila de perfis (like/skip) em /app/company/jobs/[id].
  │    Candidato avalia as vagas do feed (like/skip) em /app/jobs.
  │
  └─ Like dos dois lados → status `matched`
       + evento NATS `jobmatch.match.created`
       + candidato entra na fila ativa de recrutamento.
```

---

## Módulos

- `user` — cadastro, autenticação BFF, perfil público e histórico por períodos ✅
- `company` — empresa do recrutador (uma por usuário) ✅
- `job` — vagas com critérios de triagem (tecnologia + meses líquidos mínimos) ✅
- `match` — funil prematch + TinderJob + interesse mútuo ✅
- `notification` — fila NATS para e-mails e eventos em tempo real (planejado)
- `github-sync` — sincronização de projetos via GitHub API (planejado)
