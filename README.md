<div align="center">

# 💜 JobMatch

**O "Tinder de vagas" open-source com triagem automatizada por experiência líquida**

Candidatos preenchem o perfil **uma única vez**; o sistema calcula o tempo real de cada stack,
executa a triagem em lote e habilita a dinâmica de match mútuo entre candidatos e empresas.

![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)
![Next.js](https://img.shields.io/badge/Next.js-15-000000?logo=nextdotjs&logoColor=white)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)
![NATS](https://img.shields.io/badge/NATS-JetStream-27AAE1?logo=natsdotio&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white)
![MinIO](https://img.shields.io/badge/MinIO-S3-C72E49?logo=minio&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-green)

[Sobre](#-sobre-este-projeto-portfólio) · [Telas](#-conheça-o-sistema-tela-a-tela) · [Como funciona](#-o-funil-de-match) · [Arquitetura](#-arquitetura) · [Rodando local](#-setup-local)

</div>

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

## 📸 Conheça o sistema tela a tela

Todos os prints abaixo são do sistema real rodando localmente, com dados de demonstração.

### A porta de entrada

A landing apresenta a proposta: triagem por **experiência líquida** (tempo real somado por períodos fechados, sem contar hiatos) e simulador interativo de match.

![Landing page](docs/screenshots/01-landing.png)

O acesso usa **autenticação BFF**: o backend Go troca as credenciais com o Keycloak e devolve cookies `HttpOnly` — nenhum token fica exposto ao JavaScript.

![Tela de login](docs/screenshots/02-login.png)

### 👩‍💻 Jornada do candidato

**1. Perfil único.** O candidato preenche o histórico profissional uma única vez, por períodos fechados, vinculando as tecnologias usadas em cada experiência. O sistema calcula o tempo líquido de cada stack automaticamente (deduplicando períodos sobrepostos):

![Perfil do candidato](docs/screenshots/03-perfil-candidato.png)

**2. Portal de matches.** Nada de se candidatar às cegas: aqui só aparecem vagas em que o candidato **já passou na triagem automatizada** — com o comparativo critério × experiência transparente. Um clique em "Tenho Interesse" e, se a empresa também curtiu, é match:

![Feed do candidato](docs/screenshots/04-feed-candidato.png)

### 🏢 Jornada da empresa

**1. Criar a empresa.** Qualquer usuário pode abrir o painel da empresa e cadastrá-la:

![Minha empresa](docs/screenshots/05-minha-empresa.png)

**2. Publicar vagas com critérios objetivos.** Cada vaga define faixa salarial, modelo de trabalho e os critérios de triagem: tecnologia + meses líquidos mínimos. Ao publicar, a varredura em lote roda na hora:

![Painel de vagas](docs/screenshots/06-painel-vagas.png)

**3. TinderJob.** A empresa não recebe uma pilha de currículos — recebe uma fila de perfis **pré-aprovados pela triagem**, ordenados por compatibilidade, para avaliar em segundos com like/skip:

![TinderJob](docs/screenshots/07-tinderjob.png)

**4. Funil completo.** A visão kanban acompanha cada candidato pelo pipeline: triagem → interesse da empresa → match mútuo → descartados:

![Funil da vaga](docs/screenshots/08-funil.png)

---

## 🔄 O funil de match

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

O diferencial da triagem é o **cálculo de experiência líquida**: em vez de inferir senioridade pelo ano em que o profissional começou com uma stack, o algoritmo soma apenas os períodos fechados em que ela foi realmente usada, mesclando sobreposições e ignorando hiatos de carreira.

---

## 🧱 Arquitetura

### Stack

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

### Estrutura do Monorepo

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
│   │   │   ├── user/           # Cadastro, auth BFF, perfil e experiências
│   │   │   ├── company/        # Empresa do recrutador
│   │   │   ├── job/            # Vagas + critérios de triagem
│   │   │   └── match/          # Funil: prematch, TinderJob, match mútuo
│   │   │       ├── domain/     # Entidade + regras
│   │   │       ├── handler/    # HTTP (Gin)
│   │   │       ├── service/    # Casos de uso
│   │   │       └── repository/ # Interface + implementação GORM
│   │   └── router/             # Montagem de rotas e injeção de dependências
│   └── pkg/
│       └── customerrors/       # Erros RFC 7807
├── frontend/                   # Next.js App Router
│   └── src/
│       ├── app/                # Rotas (landing, auth, app do candidato e da empresa)
│       ├── components/         # TinderJob, TechSelect, AppHeader...
│       ├── styles/             # Design tokens (CSS Custom Properties)
│       └── services/           # Funções de integração com a API
├── migrations/                 # Flyway SQL (convenção Vx__descricao.sql)
├── infra/keycloak/             # Realm export para setup inicial
├── docs/screenshots/           # Prints do sistema usados neste README
├── .context/                   # Tech Specs e especificações funcionais
├── docker-compose.yml          # Todos os serviços de infraestrutura
├── go.work                     # Go workspace (monorepo)
├── Makefile                    # Comandos de desenvolvimento
└── .env.example                # Variáveis de ambiente necessárias
```

### Backend modular

O backend segue uma **arquitetura modular por domínio**, inspirada em Clean Architecture:

- **Handler** — recebe e valida o request HTTP, chama o Service.
- **Service** — orquestra os casos de uso; não conhece HTTP nem banco diretamente.
- **Repository** — encapsula o acesso ao banco via GORM com suporte a transações.
- **Domain** — entidade pura, sem dependências externas.
- **Infra** — clientes de Postgres, Redis, NATS, MinIO e Keycloak inicializados no `main.go` e injetados via `router.Deps`.

Erros seguem o padrão **RFC 7807** (`application/problem+json`) via `pkg/customerrors`.

### Fluxo de registro (exemplo de transação distribuída)

```
POST /api/v1/auth/register (multipart/form-data)
  │
  ├─ Handler valida campos + tamanho do avatar
  │
  ├─ Service.Execute()
  │   ├─ 1. Keycloak.CreateUser() → retorna keycloakID
  │   ├─ 2. db.Transaction()
  │   │       ├─ MinIO.UploadAvatar() → converte para AVIF
  │   │       └─ repo.Create(user com UUIDv7)
  │   └─ 3. Se tx falhar → Keycloak.DeleteUser() (rollback de compensação)
  │
  └─ 201 Created { id, email, email_verified, avatar_url }
```

---

## 🚀 Setup Local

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

### Migrations

Convenção Flyway: `Vx__descricao_com_underscores.sql`

```bash
make migrate        # aplica migrations pendentes
make migrate-info   # lista status de cada migration
make migrate-repair # corrige checksums corrompidos
```

---

## 📐 Convenções do Projeto

- **Erros HTTP** sempre em formato RFC 7807 (`application/problem+json`)
- **IDs** gerados como **UUIDv7** no backend (ordenáveis por tempo)
- **Avatares** armazenados em AVIF no MinIO (menor tamanho, melhor qualidade)
- **Schema PostgreSQL:** `project-manager` (todos os objetos dentro deste schema)
- **Variáveis de ambiente** carregadas via Viper (`.env` + variáveis do SO)
- **Design tokens** SCSS em `frontend/src/styles/_tokens.scss` — nenhum valor hardcoded nos componentes
- **Tech Specs** em `.context/specs/` — cada feature nasce de uma spec (SDD)

---

## 🗺️ Módulos

| Módulo | Descrição | Status |
|---|---|---|
| `user` | Cadastro, autenticação BFF, perfil público e histórico por períodos | ✅ |
| `company` | Empresa do recrutador (uma por usuário) | ✅ |
| `job` | Vagas com critérios de triagem (tecnologia + meses líquidos mínimos) | ✅ |
| `match` | Funil prematch + TinderJob + interesse mútuo + evento NATS | ✅ |
| `notification` | Fila NATS para e-mails e eventos em tempo real | ✅ |
| `github-sync` | Sincronização de projetos via GitHub API | 🔜 |

---

<div align="center">

Feito com 💜 por **[Ricardo Oliveira](https://github.com/Roliveira96)** — se este projeto te ajudou, deixe uma ⭐!

</div>
