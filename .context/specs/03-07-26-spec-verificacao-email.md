# Tech Spec / SDD: Fluxo de Verificação de E-mail (Email Verification Flow)

**Data:** 03/07/2026

**Escopo:** Ambos (Backend & Frontend)

**Módulos:** user, notification

**Contexto de Tela:** `/auth/verify-email`, `/auth/login` (exibição de alerta)

**Prioridade sugerida:** Alta

---

## 1. Contexto e Problema (Context & Problem Statement)

No cadastro de usuários ([30-06-26-spec-cadastro-publico-usuario.md](file:///home/ricardo/Desktop/job-match/.context/specs/30-06-26-spec-cadastro-publico-usuario.md)), o campo `EmailVerified` é persistido localmente como `false` por padrão. Contudo, atualmente não existe um fluxo lógico para transitar esse estado para `true`. Usuários cadastrados não conseguem validar suas contas, o que impede a governança de acesso a recursos restritos (como criar empresas ou manifestar interesse em vagas).

Precisamos implementar um mecanismo de verificação de e-mail seguro baseado em tokens temporários enviados por e-mail, integrando as tabelas locais do Postgres, a API administrativa do Keycloak e o módulo de notificações do NATS.

---

## 2. Objetivos (Goals)

* Gerar um token de verificação de e-mail criptograficamente seguro e temporário (expiração em 24 horas) ao registrar o usuário.
* Integrar o fluxo com o módulo de notificações assíncronas para disparar o link de ativação por e-mail.
* Criar uma tela no frontend Next.js para processar o token e dar feedback visual de sucesso/erro.
* Atualizar o estado da conta no Postgres (`email_verified = true`) e sincronizar esse estado no Keycloak (definir atributo `emailVerified = true`) de forma atômica no backend.

---

## 3. Proposta de Solução (Proposed Solution)

### 3.1. Fluxo Lógico (Backend Go)

1. **Geração do Token (no cadastro):**
   - Durante a execução de `RegisterService.Execute()`, além de criar o usuário, geramos um UUIDv7 como token de verificação.
   - Esse token é persistido na tabela `user_email_verifications` associado ao `user_id` com expiração de 24 horas.
   - O payload do evento `jobmatch.user.registered` passa a conter esse `verification_token`.

2. **Envio do E-mail (via Notification Worker):**
   - O worker consome o evento e monta o link: `http://localhost:3001/auth/verify-email?token=<token>`.
   - Um e-mail HTML contendo o link de ativação é enviado para o usuário.

3. **Verificação do Token (endpoint de ativação):**
   - Ao receber a chamada `POST /api/v1/auth/verify-email`, o backend:
     - Localiza o token na tabela.
     - Valida se o token não expirou ou já foi utilizado.
     - Atualiza o registro do usuário para `email_verified = true`.
     - Atualiza o usuário correspondente no Keycloak via API administrativa (`emailVerified: true`).
     - Remove o token de verificação para evitar reuso.

```
[Cadastro] -> Gera Token -> Salva no Banco -> Dispara Evento NATS
                                                    |
                                                    v
[Mailpit]  <- Envia E-mail com Link <- [Notification Worker] consome
    |
    v (Usuário clica)
[Frontend /auth/verify-email?token=xxx]
    |
    v (Chama POST /api/v1/auth/verify-email)
[Backend Go] -> Valida Token -> Atualiza Postgres & Keycloak -> Retorna 200 OK
```

### 3.2. Frontend (Next.js & SCSS Modules)

* **Alerta no `/auth/login`:** Caso o usuário tente se logar com e-mail pendente de verificação, a API BFF do backend retornará a flag `email_verified: false`. O frontend apresentará um banner informativo alertando sobre a necessidade de ativação da conta.
* **Página de Verificação `/auth/verify-email`:** 
  - Lê o parâmetro de query `token` da URL.
  - Exibe um estado de carregamento (*loader*) enquanto faz a requisição `POST /api/v1/auth/verify-email`.
  - Exibe tela de sucesso com botão para login caso a resposta seja positiva, ou tela de erro (token expirado/inválido) com opção de "Reenviar e-mail de verificação".

---

## 4. Modelo de Dados (Data Model)

Criaremos a tabela `user_email_verifications` através da migration `V6__create_email_verifications_table.sql`:

```sql
CREATE TABLE "project-manager".user_email_verifications (
    token VARCHAR(36) PRIMARY KEY, -- UUIDv7
    user_id VARCHAR(36) NOT NULL REFERENCES "project-manager".users(id) ON DELETE CASCADE,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_email_verifications_token ON "project-manager".user_email_verifications(token);
```

---

## 5. Contrato de API (API Contract)

### `POST /api/v1/auth/verify-email`
Verifica a conta associada ao token.
- **Payload:** `{"token": "uuid-do-token"}`
- **Responses:**
  - `200 OK`: `{ "message": "E-mail verificado com sucesso!" }`
  - `400 Bad Request`: `{ "error": "Token inválido ou expirado." }`

### `POST /api/v1/auth/verify-email/resend`
Reenvia o e-mail de ativação para uma conta ainda não verificada.
- **Payload:** `{"email": "usuario@email.com"}`
- **Responses:**
  - `200 OK`: `{ "message": "Novo link de ativação enviado." }`
  - `400 Bad Request`: `{ "error": "Este e-mail já foi verificado." }`
  - `404 Not Found`: `{ "error": "Usuário não localizado." }`

---

## 6. Impacto e Riscos (Impact & Risks)

* **Inconsistência Transacional (Postgres vs Keycloak):** Falha ao atualizar o Keycloak depois de atualizar o Postgres.
  - *Mitigação:* Executar a escrita local dentro de uma transação. A chamada da API do Keycloak deve ocorrer e retornar com sucesso *antes* de commitar a transação local. Se o Keycloak falhar, a transação local faz rollback.

---

## 7. Critérios de Aceite (Acceptance Criteria)

* `[ ]` Usuários recém-cadastrados devem receber a flag `email_verified = false`.
* `[ ]` Um token UUIDv7 de ativação com expiração de 24 horas deve ser inserido no banco para cada novo cadastro.
* `[ ]` O link no e-mail recebido deve direcionar corretamente para a URL do frontend Next.js.
* `[ ]` A página `/auth/verify-email` deve consumir o endpoint de verificação e exibir visualmente se a conta foi ativada ou se o token falhou.
* `[ ]` Após a ativação, o registro local no Postgres e o cadastro no Keycloak devem refletir `emailVerified = true`.
* `[ ]` Tokens utilizados devem ser deletados, impedindo a verificação duplicada.

---

## 8. Plano de Testes (Test Plan)

* **Testes Unitários:**
  - Testar a expiração do token (token com data passada deve retornar erro).
  - Testar fluxo de sucesso e alteração do estado das entidades.
* **Smoke E2E Test:**
  - Cadastrar nova conta via frontend.
  - Acessar o Mailpit, copiar o link de ativação enviado.
  - Abrir o link em um novo navegador/aba, observar o loader e a mensagem final de sucesso.
  - Tentar fazer login e verificar se o banner de e-mail não verificado desapareceu.
  - Acessar o console admin do Keycloak para confirmar que o atributo "Email Verified" daquele usuário está marcado como "Yes".
