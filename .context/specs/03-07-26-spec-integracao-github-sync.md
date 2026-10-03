# Tech Spec / SDD: Sincronização de Projetos via GitHub API (github-sync)

**Data:** 03/07/2026

**Escopo:** Ambos (Backend & Frontend)

**Módulos:** github-sync, user

**Contexto de Tela:** `/app/profile`, `/app/profile/github-sync`, `/u/[username]`

**Prioridade sugerida:** Média

---

## 1. Contexto e Problema (Context & Problem Statement)

No **JobMatch**, a senioridade e competências do candidato são calculadas a partir de dados estruturados e de seu portfólio. Atualmente, o cadastro de projetos e competências é puramente manual. Para otimizar a experiência do candidato, queremos permitir a importação direta de seus repositórios do GitHub. 

A falta de uma integração com o GitHub exige que os candidatos preencham manualmente o nome do projeto, tecnologias e URLs, gerando atrito de onboarding. Com a sincronização automática, podemos puxar as linguagens primárias, descrições e links de forma estruturada, enriquecendo o perfil público do candidato.

---

## 2. Objetivos (Goals)

* Permitir que o candidato conecte seu perfil com a conta do GitHub.
* Buscar, de forma assíncrona ou sob demanda, a lista de repositórios públicos do usuário via API do GitHub.
* Armazenar os metadados dos projetos (nome, descrição, linguagem principal, URL do repositório, número de estrelas) no banco de dados local.
* Exibir os projetos sincronizados no perfil público do candidato (`/u/[username]`) e na tela de configuração do perfil.
* Proporcionar um mecanismo para que o candidato possa marcar quais projetos sincronizados ele deseja destacar em seu perfil.

---

## 3. Proposta de Solução (Proposed Solution)

### 3.1. Backend (Go)

Criaremos um módulo sob [backend/internal/module/github-sync/](file:///home/ricardo/Desktop/job-match/backend/internal/module/github-sync/) contendo:
* **handler:** Endpoints para iniciar o fluxo de autenticação/vinculação e solicitar sincronização manual.
* **service:** Integração HTTP com a API pública do GitHub (`api.github.com`).
* **repository:** Operações de banco para salvar e listar os projetos vinculados.

O fluxo de sincronização funcionará da seguinte forma:
1. O usuário fornece o seu GitHub Username na tela de configurações do perfil. (Como MVP, não faremos fluxo OAuth completo; apenas vinculação de Username público para consumir a API pública de repositórios: `GET /users/{username}/repos`).
2. O backend faz a chamada para o GitHub, filtra os repositórios públicos (excluindo forks por padrão, a menos que configurado o contrário) e os persiste associados ao `user_id`.
3. Para otimizar a performance e evitar *Rate Limiting* do GitHub, a listagem local servirá como cache. Uma nova sincronização manual só poderá ser solicitada a cada 15 minutos.

```
+----------+   Digita Username   +--------------+   GET /users/{user}/repos   +--------------+
| Candidate| ------------------> |  Backend Go  | --------------------------> |  GitHub API  |
+----------+                     +--------------+                             +--------------+
     ^                                  |                                             |
     | Retorna lista                    | Salva/Atualiza                              | Retorna JSON
     |                                  v                                             v
+----------+                     +--------------+                             +--------------+
| Frontend | <------------------ |  PostgreSQL  | <--------------------------- |   Response   |
+----------+                     +--------------+                             +--------------+
```

### 3.2. Frontend (Next.js & SCSS Modules)

* **Tela `/app/profile` (Configuração):** Adicionar seção "Integração GitHub" onde o usuário insere seu username e clica em "Sincronizar". Exibe lista de repositórios importados com checkboxes para "Destacar no Perfil".
* **Tela `/u/[username]` (Perfil Público):** Renderizar um grid com os cards dos projetos destacados do GitHub, com links diretos, linguagem principal e contagem de estrelas (estilizados com o tema corrente Light/Dark).

---

## 4. Modelo de Dados (Data Model)

Criaremos a tabela `user_github_repositories` através de uma migration Flyway `V5__create_github_repositories_table.sql`:

```sql
CREATE TABLE "project-manager".user_github_repositories (
    id VARCHAR(36) PRIMARY KEY, -- UUIDv7
    user_id VARCHAR(36) NOT NULL REFERENCES "project-manager".users(id) ON DELETE CASCADE,
    repo_github_id BIGINT NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    html_url VARCHAR(500) NOT NULL,
    primary_language VARCHAR(50),
    stars_count INT DEFAULT 0,
    is_featured BOOLEAN DEFAULT FALSE,
    synced_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT unique_user_repo UNIQUE (user_id, repo_github_id)
);

CREATE INDEX idx_user_github_repos_user ON "project-manager".user_github_repositories(user_id);
```

---

## 5. Contrato de API (API Contract)

Rotas autenticadas sob o `AuthMiddleware`:

### `POST /api/v1/user/github/sync`
Inicia a sincronização dos repositórios do username cadastrado no perfil.
- **Payload:** Nulo (usa o username já salvo no perfil do usuário).
- **Responses:**
  - `200 OK`: `{ "message": "Sincronização realizada com sucesso", "count": 12 }`
  - `400 Bad Request`: `{ "error": "Username do GitHub não configurado no perfil." }`
  - `429 Too Many Requests`: `{ "error": "Aguarde 15 minutos entre as sincronizações." }`

### `GET /api/v1/user/github/repositories`
Retorna a lista de repositórios importados e salvos localmente.
- **Response:**
  - `200 OK`: `[{ "id": "uuid", "name": "job-match", "description": "...", "html_url": "...", "primary_language": "Go", "stars_count": 42, "is_featured": true }]`

### `PUT /api/v1/user/github/repositories/featured`
Atualiza a lista de repositórios destacados no perfil.
- **Payload:** `{"featured_repo_ids": ["uuid-1", "uuid-2"]}`
- **Response:**
  - `200 OK`: `{ "message": "Destaques atualizados." }`

---

## 6. Impacto e Riscos (Impact & Risks)

* **GitHub API Rate Limits:** A API pública do GitHub limita requisições não autenticadas a 60 por hora por IP.
  - *Mitigação 1:* Persistir os dados localmente no PostgreSQL e exibir a partir do banco de dados (funcionando como cache local).
  - *Mitigação 2:* Implementar controle de *Cooldown* (15 minutos) por usuário antes de permitir nova requisição ao GitHub.
  - *Mitigação 3:* Configurar um Personal Access Token (PAT) corporativo no backend para fazer as requisições autenticadas (aumentando o limite para 5000 requisições por hora).

---

## 7. Critérios de Aceite (Acceptance Criteria)

* `[ ]` O usuário deve conseguir salvar seu username do GitHub na página de configurações do perfil.
* `[ ]` Ao solicitar a sincronização, o backend Go deve ler a API do GitHub, salvar/atualizar os registros no Postgres e retornar a lista.
* `[ ]` O sistema deve impedir solicitações de sincronização repetidas em menos de 15 minutos para o mesmo usuário.
* `[ ]` O usuário deve conseguir marcar até 6 repositórios como "destacados".
* `[ ]` O perfil público do usuário deve renderizar uma seção estilizada exibindo os repositórios destacados com layout consistente nos temas Light e Dark.

---

## 8. Plano de Testes (Test Plan)

* **Teste Unitário (Service):**
  - Mockar o cliente HTTP do GitHub para simular respostas bem-sucedidas (JSON válido com repositórios) e de erro (usuário inexistente, rate limit atingido).
* **Smoke E2E Test:**
  - Acessar a tela de perfil do candidato.
  - Informar um username público do GitHub (ex: `Roliveira96`) e clicar em "Salvar".
  - Clicar em "Sincronizar Repositórios" e verificar se a listagem aparece em tela.
  - Selecionar 2 repositórios como destaque, salvar e acessar a URL pública `/u/[username]` para verificar se os cards correspondentes são renderizados corretamente.
