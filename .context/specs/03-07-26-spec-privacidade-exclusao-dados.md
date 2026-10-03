# Tech Spec / SDD: Exclusão de Conta e Privacidade de Dados (LGPD/GDPR)

**Data:** 03/07/2026

**Escopo:** Ambos (Backend & Frontend)

**Módulos:** user, company, match

**Contexto de Tela:** `/app/profile` (Aba de Configurações / Excluir Conta)

**Prioridade sugerida:** Média

---

## 1. Contexto e Problema (Context & Problem Statement)

Como uma plataforma pública de recrutamento técnico que armazena informações pessoais de candidatos (nome, e-mail, biografia, histórico de trabalho) e de empresas, o **JobMatch** precisa estar em conformidade com as leis de privacidade de dados (como LGPD no Brasil e GDPR na Europa). Um direito básico assegurado a qualquer usuário é a revogação de consentimento e a exclusão definitiva de seus dados da plataforma.

Atualmente, não existe suporte a remoção ou exclusão de conta no sistema. Um usuário que queira remover suas informações fica preso no banco, e seus arquivos de mídia (avatar) continuam armazenados no MinIO. A exclusão de um usuário deve ser orquestrada com segurança para garantir a deleção em cascata e atômica nas 4 frentes: PostgreSQL, Keycloak, MinIO e Redis.

---

## 2. Objetivos (Goals)

* Disponibilizar uma interface simples e clara nas configurações de perfil para permitir a exclusão definitiva da conta.
* Implementar o endpoint de exclusão no BFF em Go que apague os registros em cascata no banco PostgreSQL (usando `ON DELETE CASCADE` ou tratamento na camada de serviço).
* Remover fisicamente o avatar do usuário de seu respectivo bucket no MinIO.
* Excluir o cadastro do usuário no Keycloak via API administrativa de forma síncrona.
* Limpar qualquer cache e índice de busca do usuário pendente no Redis.

---

## 3. Proposta de Solução (Proposed Solution)

### 3.1. Transação de Deleção Distribuída (Backend Go)

A exclusão da conta será exposta via `DELETE /api/v1/user/account`. O fluxo de execução no service de usuário será estruturado da seguinte forma:

1. **Validação de Papel e Propriedade:**
   - Se o usuário for dono de uma empresa (`company.OwnerUserID`), o sistema impedirá a deleção direta e exigirá que ele exclua a empresa primeiro ou transfira a propriedade (para evitar vagas e matches órfãos).
2. **PostgreSQL Transaction:**
   - Inicia uma transação local.
   - Remove registros de candidaturas/matches vinculados ao `user_id` em `job_matches`.
   - Remove as experiências em `user_experiences`.
   - Remove o perfil do usuário em `user_profiles` e registros relacionados.
   - Remove a linha da tabela de usuários em `users`.
3. **Remoção de Objetos no MinIO:**
   - Em caso de sucesso na transação local, o serviço deleta o arquivo de avatar do usuário (cujo nome é baseado em seu ID externo: `avatar/<keycloak_id>.avif`).
4. **Keycloak Admin API:**
   - Chama o endpoint `DELETE /admin/realms/{realm}/users/{id}` do Keycloak para desativar e deletar a conta permanentemente.
5. **Limpeza de Cache (Redis):**
   - Executa `DEL profile:<user_id>`, `DEL candidate:index:<user_id>`, e remove o usuário de todos os Sorted Sets de tecnologias (`tech:candidates:*`).

```
                                      +-------------------------+
                                      |   DELETE /user/account  |
                                      +-------------------------+
                                                   |
                             +---------------------+---------------------+
                             |                     |                     |
                             v                     v                     v
                    [Postgres Tx]              [MinIO]              [Keycloak]
                    Deleta tabelas          Deleta avatar          Deleta conta
                    locais (cascade)         daquele ID             no Realm
                             |                     |                     |
                             +---------------------+---------------------+
                                                   |
                                                   v
                                            [Redis Cache]
                                            Limpa chaves e
                                            índices de busca
```

### 3.2. Frontend (Next.js & SCSS Modules)

* **Seção de Perigo nas Configurações:** Na página `/app/profile`, criaremos uma aba de configurações avançadas contendo o botão "Excluir Minha Conta".
* **Modal de Confirmação:** O clique abrirá um modal de confirmação onde o usuário deve digitar "EXCLUIR" para habilitar a ação, prevenindo cliques acidentais.
* **Redirecionamento:** Após a exclusão bem-sucedida, a sessão é destruída no BFF (limpeza dos cookies `HttpOnly`) e o usuário é redirecionado para a Landing Page.

---

## 4. Modelo de Dados (Data Model)

A migração de banco focará em garantir que os relacionamentos de chaves estrangeiras estejam configurados para deletar em cascata (`ON DELETE CASCADE`).

Flyway Migration `V7__add_on_delete_cascade_constraints.sql`:
```sql
-- Garante deleção em cascata para perfis e experiências
ALTER TABLE "project-manager".user_profiles 
DROP CONSTRAINT IF EXISTS user_profiles_user_id_fkey,
ADD CONSTRAINT user_profiles_user_id_fkey FOREIGN KEY (user_id) REFERENCES "project-manager".users(id) ON DELETE CASCADE;

ALTER TABLE "project-manager".user_experiences
DROP CONSTRAINT IF EXISTS user_experiences_profile_id_fkey,
ADD CONSTRAINT user_experiences_profile_id_fkey FOREIGN KEY (profile_id) REFERENCES "project-manager".user_profiles(id) ON DELETE CASCADE;

-- Garante deleção em cascata nos matches
ALTER TABLE "project-manager".job_matches
DROP CONSTRAINT IF EXISTS job_matches_user_id_fkey,
ADD CONSTRAINT job_matches_user_id_fkey FOREIGN KEY (user_id) REFERENCES "project-manager".users(id) ON DELETE CASCADE;
```

---

## 5. Contrato de API (API Contract)

### `DELETE /api/v1/user/account`
Remove a conta e todos os dados associados de forma definitiva.
- **Payload:** Nulo.
- **Responses:**
  - `204 No Content`: Exclusão concluída com sucesso.
  - `400 Bad Request`: `{ "error": "Usuário é proprietário de uma empresa ativa. Exclua a empresa primeiro." }`
  - `401 Unauthorized`: Caso a sessão não seja válida.

---

## 6. Impacto e Riscos (Impact & Risks)

* **Orfandade de Registros de Empresa:** Se a empresa do usuário não for removida antes, as vagas criadas por ela continuarão listadas, quebrando a navegação de candidatos.
  - *Mitigação:* Bloquear estritamente a exclusão caso o usuário seja proprietário de empresa ativa ou automatizar a exclusão em cascata da empresa (incluindo suas vagas e matches) se o usuário concordar no modal.
* **Falha de Rede após escrita no Postgres:** Se a exclusão no Postgres funcionar, mas o Keycloak falhar por timeout de rede.
  - *Mitigação:* Executar a exclusão no Keycloak *antes* do commit da transação local do Postgres. Se a deleção no Keycloak falhar, a transação local faz rollback.

---

## 7. Critérios de Aceite (Acceptance Criteria)

* `[ ]` O botão de exclusão de conta deve exigir confirmação digitada no frontend.
* `[ ]` O sistema deve bloquear a deleção caso o usuário tenha uma empresa ativa cadastrada.
* `[ ]` A deleção deve remover todos os registros do usuário nas tabelas `users`, `user_profiles`, `user_experiences` e `job_matches` do Postgres.
* `[ ]` O arquivo de avatar correspondente deve ser expurgado do MinIO.
* `[ ]` O usuário deve ser removido permanentemente do Keycloak e não deve conseguir logar novamente.
* `[ ]` Todos os cookies HTTP da sessão BFF do frontend devem ser invalidados.

---

## 8. Plano de Testes (Test Plan)

* **Teste de Integração (Backend):**
  - Escrever cenário de teste que cria usuário, adiciona perfil, insere experiências e cria matches.
  - Chamar o service de exclusão e certificar-se de que nenhum dado órfão sobrou nas tabelas relacionais.
* **Smoke E2E Test:**
  - Registrar novo usuário, fazer upload de avatar e preencher o perfil.
  - Navegar até as configurações, clicar em "Excluir Conta", confirmar a operação.
  - Verificar se a página redirecionou para o início.
  - Tentar fazer login com as mesmas credenciais e validar o retorno de erro de credencial inexistente.
  - Acessar o console do MinIO e verificar que o avatar foi apagado.
