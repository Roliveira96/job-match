# Tech Spec / SDD: Empresa, Vagas e Funil de Match (TinderJob)

**Data:** 02/07/2026

**Escopo:** Ambos

**Módulos:** company, job, match

**Contexto de Tela:** `/app/company`, `/app/company/jobs`, `/app/company/jobs/[id]`, `/app/jobs`

**Prioridade sugerida:** Alta

---

## 1. Contexto e Problema (Context & Problem Statement)

Com o cadastro, a autenticação e o perfil público do candidato estabelecidos, o ecossistema JobMatch precisa do outro lado do marketplace: as empresas. Sem elas não existem vagas, e sem vagas a proposta central do produto — triagem automatizada em lote seguida de interesse mútuo — não se materializa.

Esta spec cobre o ciclo completo do funil: o usuário cria a empresa, a empresa publica vagas com critérios mínimos obrigatórios, o sistema executa a varredura em lote (fase 1 — prematch) comparando o **tempo líquido de experiência** dos candidatos com os critérios, e as duas partes avaliam-se mutuamente via componente estilo Tinder (fase 2 — match).

## 2. Objetivos (Goals)

* Permitir que um usuário autenticado crie e gerencie sua empresa (uma por usuário).
* Permitir que a empresa cadastre vagas com título, descrição, modelo de trabalho, faixa salarial e critérios de triagem (tecnologia + meses líquidos mínimos), validados contra as tecnologias do ecossistema.
* Executar a triagem automatizada ao publicar a vaga: candidatos com percentual de critérios atendidos ≥ 50% entram no funil como `prematched`.
* Disponibilizar o componente **TinderJob** para a empresa avaliar os perfis pré-selecionados (like/skip), ordenados por score.
* Espelhar o funil no lado do candidato: feed de vagas em que ele passou na triagem, com like/skip.
* Consolidar o **match mútuo** quando ambos curtem, movendo o candidato para a fila ativa de recrutamento e publicando o evento `jobmatch.match.created` no NATS.

---

## 3. Proposta de Solução (Proposed Solution)

### 3.1. Backend (Go)

Três módulos novos seguindo o padrão `internal/module/{dominio}/{handler,service,repository,domain}`:

* **company:** CRUD da empresa vinculada ao `owner_user_id` (UNIQUE). Erros de duplicidade retornam 409 RFC 7807.
* **job:** CRUD de vagas com `Requirements` (join `job_requirements` com coluna extra `min_months`). Vagas nascem como `draft`; a rota `POST /company/jobs/:id/publish` muda para `published` e aciona o `Screener` (interface local implementada pelo MatchService, evitando acoplamento entre módulos).
* **match:** dono da entidade `JobMatch` (par único `job_id`/`user_id`) com `score`, `status` (`prematched`/`matched`/`rejected`) e as ações independentes `company_action`/`candidate_action` (`pending`/`liked`/`skipped`).
  * `ScreenJob` varre os candidatos com experiências cadastradas, reutiliza o cálculo líquido do `ProfileService` e insere prematches via `ON CONFLICT DO NOTHING` (nunca sobrescreve decisões).
  * `ScreenCandidate` roda sob demanda ao abrir o feed do candidato, garantindo vagas novas sem depender de worker.
  * O status é derivado das ações: skip de qualquer lado → `rejected`; like dos dois lados → `matched` (dispara evento NATS).

### 3.2. Frontend (Next.js & SCSS Modules)

* `/app/company`: criação/edição da empresa com banner de acesso ao painel de vagas.
* `/app/company/jobs`: listagem + formulário de vaga com `TechSelect` e input de meses mínimos por tecnologia; ações de publicar/encerrar.
* `/app/company/jobs/[id]`: abas **TinderJob** (pilha de cards com animação de swipe, score, comparação critério × experiência líquida) e **Funil Completo** (colunas Triagem/Interesse da Empresa/Match Mútuo/Descartados).
* `/app/jobs` (candidato): substituído o mock pelo feed real de `/matches/feed`, com modal de "Match!" quando o like fecha interesse mútuo.
* Componentes novos: `TinderJob` e `AppHeader` (header autenticado compartilhado). Estilização exclusivamente via tokens de `_tokens.scss`, aderente a Light/Dark.

---

## 4. Modelo de Dados (Data Model)

Migration `V4__create_companies_jobs_and_matches_tables.sql`: tabelas `companies`, `jobs`, `job_requirements` e `job_matches` no schema `project-manager`, com UUIDv7 gerado no backend, índices em `jobs(status)` e `job_matches(job_id, status)` e `UNIQUE (job_id, user_id)`.

---

## 5. Contrato de API (API Contract)

Rotas protegidas pelo `AuthMiddleware`:

* `POST/GET/PUT /api/v1/company` — empresa do usuário.
* `POST/GET /api/v1/company/jobs`, `GET/PUT /api/v1/company/jobs/:id`, `POST .../publish`, `POST .../close`.
* `GET /api/v1/company/jobs/:id/queue` — fila do TinderJob (company_action pendente, ordenada por score).
* `GET /api/v1/company/jobs/:id/funnel` — pipeline agrupado por estágio.
* `POST /api/v1/company/jobs/:id/candidates/:userId/decision` — `{"action": "liked"|"skipped"}`.
* `GET /api/v1/matches/feed`, `GET /api/v1/matches`, `POST /api/v1/matches/:jobId/decision` — lado do candidato.

Decisões retornam `{match, matched}` para o frontend exibir o modal de match. Erros seguem RFC 7807.

---

## 6. Impacto e Riscos (Impact & Risks)

* **Custo da triagem síncrona:** a varredura roda em request (publicação/abertura de telas). Com volume alto, mover para worker NATS consumindo `job.published`. O evento de match já é publicado, preparando o terreno.
* **N+1 na montagem dos cards:** perfis são buscados individualmente por candidato do funil. Aceitável no MVP; otimizar com joins/preloads quando necessário.

---

## 7. Critérios de Aceite (Acceptance Criteria)

* `[x]` Usuário só pode ter uma empresa; segunda tentativa retorna 409 RFC 7807.
* `[x]` Vaga exige ≥ 1 critério de tecnologia validado contra a lista do ecossistema.
* `[x]` Publicar a vaga executa a triagem e popula o funil com candidatos de score ≥ 50%.
* `[x]` A fila do TinderJob exibe apenas perfis ainda não avaliados pela empresa, ordenados por score.
* `[x]` Like unilateral mantém `prematched`; like bilateral gera `matched` e evento NATS; skip de qualquer lado gera `rejected`.
* `[x]` O feed do candidato mostra apenas vagas publicadas em que ele passou na triagem e ainda não decidiu.
* `[x]` Telas novas usam exclusivamente tokens semânticos, funcionando em Light/Dark.

---

## 8. Plano de Testes (Test Plan)

* **Unitário (match/service):** `computeScore` (0%, 50%, 100%, vaga sem critérios) e `resolveStatus` (todas as combinações de ações) — implementados em `match_service_test.go`.
* **Smoke E2E via API:** registrar candidato e recrutador → perfil com experiências → empresa → vaga (Go 12m + PostgreSQL 12m) → publicar → fila com candidato a 100% → like da empresa (mantém prematched) → feed do candidato → like do candidato (matched=true) → funil com 1 em Match Mútuo. Executado com sucesso em 02/07/2026.

---

## 9. Contexto Final da IA (AI Final Context Execution)

1. **Backend:** `internal/module/company/**`, `internal/module/job/**`, `internal/module/match/**`, rotas em `internal/router/router.go`, migration `migrations/V4__create_companies_jobs_and_matches_tables.sql`.
2. **Frontend:** `src/services/company.ts`, `src/services/match.ts`, `src/app/app/company/**`, `src/app/app/jobs/page.tsx` (feed real), `src/components/TinderJob/**`, `src/components/AppHeader/**`.
