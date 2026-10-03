# JobMatch — Contexto para IA

## O que é este projeto

Plataforma open-source de recrutamento técnico. O candidato preenche o perfil uma vez; o sistema faz triagem automatizada e match com vagas. Veja `READEME.md` para a visão completa do produto.

## Stack

- **Backend:** Go 1.24, Gin, GORM, PostgreSQL 16 (schema `project-manager`)
- **Frontend:** Next.js 15, React 19, TypeScript, SCSS Modules, TanStack Query, Zustand
- **Infra:** NATS JetStream, Redis 7, MinIO, Keycloak 26, Mailpit, Flyway

## Convenções críticas

### Backend
- Todos os erros HTTP retornam RFC 7807 via `pkg/customerrors`
- IDs primários são **UUIDv7** (`github.com/google/uuid` v1.6+)
- Avatares convertidos para **AVIF** antes do MinIO
- Rollback de compensação: se o Postgres falhar após criar usuário no Keycloak, chamar `keycloak.DeleteUser()`
- Todas as tabelas ficam no schema `project-manager` do Postgres
- Padrão de módulo: `internal/module/{dominio}/{handler,service,repository,domain}`
- Injeção de dependências via `router.Deps` — nunca usar globais

### Frontend
- **Nunca** usar valores hardcoded de cor/espaçamento — sempre `var(--token-name)` de `_tokens.scss`
- Dark mode via atributo `[data-theme="dark"]` no elemento raiz
- Formulários com `react-hook-form` + `zod`
- Chamadas de API em `src/services/` (não inline nos componentes)

### Migrations
- Convenção Flyway: `Vx__descricao.sql` (maiúsculo V, dois underscores)
- Nunca alterar migrations já aplicadas — criar nova migration

## Especificações funcionais

As Tech Specs estão em `.context/specs/` com a convenção `DD-MM-YY-nome-da-feature.md`.
Sempre leia a spec relevante antes de implementar uma feature.

## Módulos existentes

| Módulo | Status | Spec |
|---|---|---|
| `user` | Implementado | `.context/specs/30-06-26-spec-cadastro-publico-usuario.md` |
| `company` | Implementado | `.context/specs/02-07-26-spec-empresa-vagas-funil-match.md` |
| `job` | Implementado | `.context/specs/02-07-26-spec-empresa-vagas-funil-match.md` |
| `match` | Implementado | `.context/specs/02-07-26-spec-empresa-vagas-funil-match.md` |
| `notification` | Implementado | `.context/specs/03-07-26-spec-modulo-notificacoes-nats.md` |

## Comandos úteis

```bash
make setup          # primeira vez: sobe infra + migrations + install deps
make up-infra       # sobe só Docker (sem flyway)
make migrate        # roda migrations pendentes
make dev-backend    # go run ./cmd/server/...
make dev-frontend   # next dev
make test-backend   # go test ./... -race
```
