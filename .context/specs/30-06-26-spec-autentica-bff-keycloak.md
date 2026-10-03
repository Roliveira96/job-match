30-06-26-spec-autentica-bff-keycloak.md30-06-26-spec-autentica-bff-keycloak.md

# Tech Spec / SDD: Autenticação via BFF Pattern e Keycloak

**Data:** 30/06/2026

**Escopo:** Ambos

**Módulo:** user

**Contexto de Tela:** `/auth/login`

**Prioridade sugerida:** Alta

---

## 1. Contexto e Problema (Context & Problem Statement)

Com o fluxo de cadastro estabelecido, o ecossistema JobMatch necessita de um mecanismo de autenticação robusto e seguro. Armazenar ou expor tokens de acesso diretamente no lado do cliente (como `localStorage` ou cookies acessíveis via JavaScript) abre brechas para ataques de Cross-Site Scripting (XSS) e vazamento de credenciais.

Além disso, a validação de permissões (RBAC) e o ciclo de vida da sessão precisam ser gerenciados de forma centralizada. A ausência de um fluxo de autenticação seguro impede que usuários acessem a área logada e bloqueia a capacidade do frontend de identificar se o e-mail do usuário já foi validado para gerenciar as notificações em tela.

## 2. Objetivos (Goals)

* Implementar uma tela de login pública, responsiva e aderente aos temas Light/Dark.
* Centralizar a troca de credenciais no Backend Go utilizando o padrão BFF (Backend-for-Frontend), isolando o Keycloak do contato direto com o cliente.
* Emitir e trafegar os tokens de sessão (`Access Token` e `Refresh Token`) ocultos do ecossistema JavaScript, utilizando cookies seguros de escrita exclusiva do servidor.
* Disponibilizar no payload de sucesso do BFF os dados de perfil mínimos do usuário, incluindo o estado de validação do e-mail para governança do frontend.
* Fornecer um mecanismo de invalidação de sessão (Logout) seguro que limpe os cookies do navegador e revogue o token no Keycloak simultaneamente.

---

## 3. Proposta de Solução (Proposed Solution)

### 3.1. Frontend (Next.js & SCSS Modules)

O fluxo visual de autenticação será hospedado sob a rota `/auth/login`.

* **Componentes e Estado:** Criação da página de login contendo inputs estruturados para e-mail e senha. O estado controlará a desabilitação do botão de submissão durante o envio para prevenir requisições concorrentes.
* **Consumo do Serviço:** O frontend interceptará o evento de submissão e invocará uma função centralizada do diretório de `services/`. Esta chamada enviará os dados textuais de forma limpa para a API do BFF em Go. O frontend não manipula os tokens em nenhum momento, pois eles serão injetados diretamente nos headers do navegador pelo servidor.
* **Tratamento de Sucesso:** Ao receber o retorno positivo da API do BFF, o frontend extrai os dados do perfil do usuário enviados no corpo da resposta (como nome e status do e-mail) para salvar no estado global de contexto do usuário e redireciona o fluxo para a área interna da aplicação.
* **Estilização Semântica:** O arquivo SCSS local da tela mapeará cores de fundo, bordas e estados de foco (`:focus-within`) utilizando exclusivamente as variáveis customizadas do arquivo global, garantindo transição visual instantânea sob o seletor `[data-theme="dark"]`.

### 3.2. Backend (Go — Camada de Módulo/Service)

O backend atuará como o agente de segurança intermediário (BFF) encapsulando a API OpenID Connect (OIDC) do Keycloak.

* **Handler de Login:** Receberá a requisição estruturada, validando o preenchimento correto dos formatos antes de repassar à camada de negócio.
* **Service de Autenticação:** O Service chamará o endpoint de token do Keycloak usando o fluxo de *Resource Owner Password Credentials* (ou similar configurado no Realm). Caso as credenciais sejam válidas, o Keycloak retornará o par de tokens (`access_token` e `refresh_token`).
* **Injeção de Cookies e Resposta:** O Service processará o resultado de sucesso e instruirá o Handler a injetar os tokens no cabeçalho HTTP da resposta através de cookies dedicados. Os cookies obrigatoriamente conterão as flags de segurança ativas: `HttpOnly` (impedindo leitura via JS), `Secure` (exigindo HTTPS em produção) e `SameSite=Strict` (protegendo contra CSRF).
* **Consulta de Dados de Negócio:** Na mesma cadeia de sucesso, o Service buscará no PostgreSQL, através do repositório, o registro correspondente ao ID do Keycloak para capturar a flag de validação do e-mail e a URL do avatar do usuário.
* **Tratamento de Erros:** Tentativas de login com credenciais incorretas, usuários bloqueados ou falhas de comunicação serão capturadas pelo Service. O Handler gerará respostas de erro no formato RFC 7807 por meio do pacote `customerrors`, mapeando para o status HTTP correspondente (ex: 401 Unauthorized), limpando qualquer cookie residual.
* **Endpoint de Logout:** O backend disponibilizará uma rota para expiração de sessão. O Service chamará a API do Keycloak para invalidar o `refresh_token` no servidor de identidade e o Handler responderá instruindo o navegador a zerar os cookies de autenticação.

---

## 4. Modelo de Dados (Data Model)

Sem alteração de schema. O processo realiza apenas operações de leitura (`SELECT`) na tabela existente de usuários do schema `project-manager` para correlacionar o identificador do Keycloak autenticado com o perfil local e extrair a flag de verificação pendente de e-mail.

---

## 5. Contrato de API (API Contract)

Sem endpoints novos com payloads de dados brutos ou formatos JSON detalhados aqui. A spec valida a criação de rotas de controle no backend em Go para os fluxos de Login e Logout, operando via chamadas assíncronas do Next.js. O sucesso do fluxo de entrada resulta na injeção dos cookies de segurança no cabeçalho HTTP e no envio de dados de identificação do usuário no corpo da resposta, enquanto erros seguem o padrão estruturado de erros RFC 7807.

---

## 6. Impacto e Riscos (Impact & Risks)

* **Risco de Cookies Bloqueados em Ambientes de Desenvolvimento Local:** Dependendo da configuração de portas diferentes entre o Frontend Next.js e o Backend Go no Docker Compose, restrições de segurança do navegador podem bloquear a escrita de cookies se o domínio não for estritamente idêntico.
* *Mitigação:* Configurar a infraestrutura local para rodar sob o mesmo domínio de referência ou ajustar a flag `SameSite` para permitir testes locais sem comprometer a política rígida que será aplicada no ambiente produtivo.


* **Sessões Órfãs por Logout Incompleto:** Se a chamada para o Keycloak falhar durante o logout, o token continuará ativo no servidor de identidade mesmo se o frontend limpar o estado.
* *Mitigação:* O Service do backend deve garantir que a limpeza dos cookies locais do cliente ocorra sempre, independente do sucesso absoluto da chamada HTTP de revogação enviada ao Keycloak, priorizando o bloqueio do acesso do usuário.



---

## 7. Critérios de Aceite (Acceptance Criteria)

* `[ ]` O formulário de login deve bloquear a submissão e alertar o usuário se os campos não estiverem preenchidos.
* `[ ]` Os tokens retornados pelo Keycloak nunca devem ser expostos no corpo da resposta da API ou armazenados em qualquer variável acessível via JavaScript no Frontend.
* `[ ]` Os cookies gerados pelo backend Go para armazenar o `Access Token` e o `Refresh Token` devem possuir as propriedades `HttpOnly`, `Secure` e `SameSite=Strict` ativas.
* `[ ]` Ao se autenticar com sucesso, se a flag de verificação de e-mail consultada no banco for verdadeira, o frontend deve identificar o estado e exibir o modal de alerta em tela de forma persistente.
* `[ ]` O botão de Logout deve limpar completamente os cookies do navegador, remover o contexto do usuário no frontend e invalidar a sessão no painel do Keycloak.
* `[ ]` Os elementos da tela de login devem herdar os esquemas de cores do arquivo de tokens sem apresentar variações bruscas ou quebras de contraste nos modos Light e Dark.

---

## 8. Plano de Testes (Test Plan)

### Backend

* **Cenários de Teste Unitário (Service):**
* Submeter credenciais válidas ao mock do Keycloak, realizar a consulta de dados complementares no repositório do Postgres e garantir o retorno unificado dos dados do perfil.
* Submeter credenciais inválidas e garantir que a camada de negócio propague a falha de autenticação corretamente.


* **Cenários de Teste de Integração (Handler):**
* Validar se o endpoint de login injeta corretamente os cabeçalhos `Set-Cookie` com os parâmetros de segurança exigidos na resposta de sucesso.



### Frontend

* **Fluxo de Teste Manual / E2E:**
* Acessar `/auth/login` no tema Dark, inserir e-mail e senha cadastrados previamente e clicar em entrar. Validar se o carregamento é exibido, se o redirecionamento ocorre para a área interna e se o modal de e-mail não validado aparece caso a flag esteja ativa.
* Executar o clique no botão de Logout na área interna e atestar que o sistema redireciona o usuário de volta para a tela de login, limpando o acesso.



---

## 9. Contexto Final da IA (AI Final Context Execution)

Para implementar a autenticação no repositório, os seguintes caminhos devem ser criados ou estendidos:

1. **Frontend:**
* `frontend/src/app/auth/login/page.tsx`: Interface visual com o formulário de captura de credenciais.
* `frontend/src/app/auth/login/login.module.scss`: Estilos da tela de autenticação alinhados com os design tokens.
* `frontend/src/services/auth.ts`: Adição da função de login e logout apontando para as rotas do BFF.
* `frontend/src/context/AuthContext.tsx`: Contexto React para manter o estado em memória dos dados públicos do usuário autenticado (como nome, avatar e status do e-mail).


2. **Backend:**
* `backend/internal/module/user/handler/auth_handler.go`: Handlers HTTP para processar as rotas públicas de login e logout.
* `backend/internal/module/user/service/auth_service.go`: Camada lógica responsável pela integração OIDC com o Keycloak, leitura da tabela do Postgres e montagem dos cookies de resposta seguros.



**Ordem de Implementação Recomendada:** Iniciar pela integração do service em Go com a API de tokens do Keycloak e a lógica de cookies no Handler. Em seguida, estruturar o contexto de autenticação no frontend Next.js e, por fim, criar os elementos visuais e de estilo da tela de login.
