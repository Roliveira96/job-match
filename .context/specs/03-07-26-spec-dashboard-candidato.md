# Tech Spec / SDD: Painel do Candidato e Histórico de Matches (Candidate Dashboard)

**Data:** 03/07/2026

**Escopo:** Ambos (Backend & Frontend)

**Módulos:** match, user

**Contexto de Tela:** `/app/dashboard`, `/app/matches`

**Prioridade sugerida:** Média

---

## 1. Contexto e Problema (Context & Problem Statement)

A mecânica de interesse mútuo do **JobMatch** permite que candidatos e empresas expressem intenções de forma bilateral (TinderJob). Quando ambas as partes dão "Like", o match é consolidado (`status = matched`). 

Contudo, no momento, a interface do candidato é limitada ao feed de vagas para decisão de swipe (`/app/jobs`) e edição do perfil (`/app/profile`). Não existe uma tela centralizada (Dashboard) onde o candidato possa acompanhar seus matches bem-sucedidos, obter informações de contato da empresa (e-mail/link), visualizar o histórico de vagas avaliadas (liked/skipped) ou monitorar convites de empresas que já deram like e aguardam sua resposta. 

Precisamos de um Painel do Candidato robusto que organize o fluxo de pós-match, dando visibilidade e permitindo o avanço nas etapas de contratação.

---

## 2. Objetivos (Goals)

* Criar uma nova rota no frontend Next.js `/app/dashboard` (ou `/app/matches`) dedicada ao candidato.
* Listar todos os matches mútuos ativos, exibindo informações da empresa (logo, nome, link, e-mail de contato) e da vaga (cargo, salário, descrição).
* Exibir uma seção de "Vagas em Destaque" onde empresas já demonstraram interesse no candidato (like unilateral da empresa) e aguardam seu swipe de retorno no feed.
* Implementar o histórico de decisões anteriores (vagas curtidas e puladas) para controle pessoal do candidato.
* Criar os endpoints de backend necessários para agrupar e retornar os dados consolidados do candidato.

---

## 3. Proposta de Solução (Proposed Solution)

### 3.1. Backend (Go)

Aprimoraremos o módulo `match` adicionando novas consultas focadas no ID do usuário autenticado:
* **Fila de Matches Mútuos:** Query na tabela `job_matches` filtrando por `user_id = :userID AND status = 'matched'`. Faremos o pre-load das tabelas `jobs` e `companies` para retornar os detalhes da vaga e da empresa (incluindo o e-mail de contato do recrutador).
* **Fila de Convites Pendentes:** Query na tabela `job_matches` filtrando por `user_id = :userID AND company_action = 'liked' AND candidate_action = 'pending'`. Isso ajudará a destacar na UI quais vagas no feed merecem atenção imediata do candidato.

As consultas serão expostas em um endpoint consolidado: `GET /api/v1/matches/dashboard`.

### 3.2. Frontend (Next.js & SCSS Modules)

Criaremos a página `/app/dashboard` que atuará como home do painel do candidato após o login:
* **Aba de Matches Mútuos:** Grid de cards exibindo os matches estabelecidos. Cada card mostrará o cargo, nome da empresa, modalidade de trabalho, faixa salarial, e um botão de ação rápida "Entrar em Contato" (que abre o cliente de e-mail padrão ou exibe o contato).
* **Banner de Convite Pendente:** Um alerta visual caso haja empresas aguardando o swipe do candidato (redirecionando-o para o feed `/app/jobs`).
* **Aba de Histórico:** Tabela simples ou lista contendo as vagas onde o candidato deu "Like" ou "Skip", com status atual de cada vaga (ex: "Aguardando resposta da empresa", "Finalizado").
* **Aesthetics:** Utilização de animações suaves ao alternar abas e carregar cards, com suporte completo a cores semânticas Dark/Light.

```
       +---------------------------------------------+
       |   Candidate Dashboard (/app/dashboard)      |
       +---------------------------------------------+
       | [ Alerta: 2 empresas querem te conhecer! ]  | -> Link para /app/jobs
       +---------------------------------------------+
       |  Abas:  [ Matches (3) ]   [ Histórico ]     |
       +---------------------------------------------+
       |                                             |
       |  [ Card Match Tech Corp ]                   | -> Info de contato
       |  Cargo: Go Developer                        |
       |  Contato: recrutamento@techcorp.com         |
       |                                             |
       +---------------------------------------------+
```

---

## 4. Modelo de Dados (Data Model)

Sem alterações no schema de banco. As informações já existem nas tabelas `jobs`, `companies` e `job_matches`, necessitando apenas de queries otimizadas com joins no GORM.

---

## 5. Contrato de API (API Contract)

### `GET /api/v1/matches/dashboard`
Retorna os dados agrupados para compor a tela do candidato.
- **Response:**
  ```json
  {
    "matches": [
      {
        "id": "uuid-match",
        "job_title": "Backend Engineer Go",
        "work_model": "Remote",
        "salary_max": 15000,
        "company_name": "Tech Corp",
        "company_email": "recrutamento@techcorp.com",
        "matched_at": "2026-07-02T15:04:05Z"
      }
    ],
    "pending_invites_count": 2,
    "history": [
      {
        "job_title": "Frontend React",
        "company_name": "Design Inc",
        "my_action": "liked",
        "status": "prematched"
      }
    ]
  }
  ```

---

## 6. Impacto e Riscos (Impact & Risks)

* **Exposição de E-mail do Recrutador:** Disponibilizar o e-mail corporativo da empresa antes do match.
  - *Mitigação:* O backend deve garantir rigorosamente que o e-mail de contato da empresa (`company_email`) só seja incluído na resposta da API para registros onde o status seja estritamente `matched` (match mútuo). Convites ou vagas no feed não devem expor dados de contato diretos para evitar SPAM.

---

## 7. Critérios de Aceite (Acceptance Criteria)

* `[ ]` Apenas candidatos autenticados podem acessar a rota `/app/dashboard`.
* `[ ]` A lista de Matches Mútuos deve exibir apenas as vagas em que o status seja `matched`.
* `[ ]` O e-mail de contato do recrutador não deve ser enviado no payload de vagas do feed ou de histórico pendente.
* `[ ]` Caso existam empresas que deram like no candidato e ele ainda não decidiu, o dashboard deve apresentar um banner chamativo redirecionando-o para o feed de swiping.
* `[ ]` O design visual deve ser consistente com o ecossistema de tokens CSS.

---

## 8. Plano de Testes (Test Plan)

* **Teste de Integração (Backend):**
  - Validar se a API `/api/v1/matches/dashboard` não expõe e-mails de empresas se o match for apenas unilateral.
  - Garantir o correto retorno das chaves estruturadas.
* **Smoke E2E Test:**
  - Logar como recrutador e dar Like no candidato "A".
  - Logar como candidato "A", acessar `/app/dashboard`, verificar se o banner de convite pendente aparece.
  - Navegar para `/app/jobs` e dar Like na vaga do recrutador.
  - Retornar a `/app/dashboard` e verificar se a vaga agora aparece na listagem de "Matches" com o e-mail correto para contato.
