30-06-26-spec-cadastro-publico-usuario.md

# Tech Spec / SDD: Cadastro Público de Usuário e Integração Identity Provider

**Data:** 30/06/2026

**Escopo:** Ambos

**Módulo:** user

**Contexto de Tela:** `/auth/register`

**Prioridade sugerida:** Alta

---

## 1. Contexto e Problema (Context & Problem Statement)

Atualmente, o ecossistema JobMatch não possui um mecanismo de aquisição de usuários. Para que a plataforma funcione como um ecossistema open-source de recrutamento, é imperativo estabelecer uma porta de entrada padronizada, segura e centralizada.

O desafio reside em garantir que o fluxo de criação de conta reconcilie três pilares simultaneamente de forma atômica: a autenticação centralizada e emissão de credenciais (via Keycloak), o armazenamento de dados estruturados e relacionais de negócio (via PostgreSQL no schema `project-manager`) e o upload de arquivos de mídia (via MinIO com compressão otimizada). A ausência deste fluxo impede qualquer progressão nas jornadas de candidatos e recrutadores.

## 2. Objetivos (Goals)

* Disponibilizar uma interface de formulário pública e responsiva para captura dos dados cadastrais iniciais do usuário.
* Processar o fluxo de registro via Backend utilizando o padrão BFF (Backend-for-Frontend), encapsulando a comunicação com o Keycloak.
* Garantir a persistência local do perfil do usuário no PostgreSQL de forma síncrona e vinculada ao ID do Identity Provider.
* Realizar o processamento e compressão da foto de perfil diretamente em formato AVIF antes do armazenamento definitivo no MinIO.
* Registrar o estado de verificação pendente de e-mail como um atributo persistido para governança da UI (exibição de avisos em tela).

---

## 3. Proposta de Solução (Proposed Solution)

### 3.1. Frontend (Next.js & SCSS Modules)

A interface será implementada sob a rota pública `/auth/register`. O formulário utilizará o estado local para gerenciar os inputs textuais e o buffer do arquivo de imagem selecionado para a foto.

* **Componentes:** Criação do componente de página e subcomponentes especializados para o upload e preview da foto de perfil, tratando estados visuais de arrastar e soltar (drag-and-drop).
* **Tratamento de Mídia:** O frontend enviará os dados textuais e o arquivo binário da foto utilizando a codificação `multipart/form-data` para o endpoint unificado do BFF em Go.
* **Gerenciamento de Estilos:** Uso exclusivo do ecossistema de CSS Custom Properties mapeadas. Centralização de seletores baseados no atributo `[data-theme="dark"]` para controle de inversão de luminância nos campos de input e botões de submissão.
* **Tratamento de Estado Visual:** Abordagem de feedback em tempo real para os estados de carregamento (*loading*), bloqueando interações em submissões duplicadas, e renderização de mensagens de validação vindas da API.

### 3.2. Backend (Go — Camada de Módulo/Service)

O fluxo backend será centralizado em um Handler do módulo de usuários, mapeado sob uma rota pública dedicada no roteador HTTP.

* **Validação de Entrada:** O Handler será responsável por analisar o request do tipo `multipart/form-data`, extraindo as strings dos campos textuais e o ponteiro do arquivo de imagem. Validações básicas de formato de e-mail, tamanho máximo do arquivo de imagem e preenchimento de campos obrigatórios serão feitas estritamente nesta camada.
* **Camada de Service e Integração Keycloak:** O Service invocará a API administrativa do Keycloak para injetar o novo usuário no Realm do projeto, enviando o e-mail, nome, sobrenome e definindo a credencial de senha inicial. O Keycloak retornará o ID único gerado.
* **Persistência Relacional:** Com o ID do Keycloak em mãos, o Service inicializará uma transação do GORM utilizando o padrão `.WithTx(tx)`. Será gerado o UUIDv7 nativo do sistema para a chave primária da entidade local. O registro será gravado no banco de dados contendo uma flag booleana de e-mail não validado (setada como verdadeira) e o ID de referência do Keycloak.
* **Processamento de Imagem e Storage:** O arquivo de imagem recebido passará por uma rotina de decodificação no backend, sendo processado e comprimido obrigatoriamente para o formato AVIF. O buffer resultante será transmitido via SDK para o bucket específico de avatares públicos no MinIO, gerando uma URL estática e canônica que será salva no perfil do usuário dentro da mesma transação de banco de dados.
* **Tratamento de Erros:** Qualquer falha na chamada do Keycloak ou na persistência local interromperá o fluxo, acionando o rollback transacional e gerando uma resposta com a estrutura padronizada RFC 7807 através do pacote `customerrors`.

---

## 4. Modelo de Dados (Data Model)

Sem alteração de schema. O banco de dados operará sob o schema `project-manager` através da estrutura relacional da tabela de usuários existente. O modelo contemplará o mapeamento lógico das colunas de identificação primária (UUIDv7), campos de texto para nome, sobrenome, e-mail e URL do avatar, além de uma coluna do tipo lógico/booleano para marcar o status de validação pendente de e-mail e um campo de texto indexado para o ID externo do Keycloak.

---

## 5. Contrato de API (API Contract)

Sem endpoints novos em termos de contratos JSON expostos ou payloads brutos detalhados aqui. A comunicação ocorrerá via transporte nativo `multipart/form-data` para submissão de formulário composto por campos textuais padrão (nome, sobrenome, e-mail, senha) e o binário da imagem, retornando códigos HTTP padronizados de sucesso (201 Created) ou as estruturas de erro em conformidade com o padrão RFC 7807 (ex: 400 Bad Request para validações falhas ou 409 Conflict para e-mails duplicados).

---

## 6. Impacto e Riscos (Impact & Risks)

* **Risco de Inconsistência entre Keycloak e Postgres:** Se o Keycloak criar o usuário com sucesso, mas a transação local do Postgres falhar (ex: queda de conexão do banco), o usuário ficará órfão no Identity Provider.
* *Mitigação:* O Service em Go encapsulará o fluxo de criação local em um bloco seguro. Em caso de falha crítica na escrita do banco de dados após a criação no Keycloak, o backend executará um comando de compensação imediato disparando um DELETE administrativo no Keycloak para o ID criado, garantindo a atomicidade lógica do processo.


* **Consumo Elevado de CPU no Processamento de Imagens:** A conversão de imagens em tempo real para AVIF no backend Go pode sobrecarregar a CPU sob alta concorrência de registros.
* *Mitigação:* Limitar rigidamente o tamanho máximo do arquivo de upload aceito no Handler e utilizar buffers otimizados de memória, evitando alocações excessivas.



---

## 7. Critérios de Aceite (Acceptance Criteria)

* `[ ]` O formulário público deve rejeitar e indicar visualmente erros de preenchimento caso algum campo obrigatório não seja fornecido.
* `[ ]` A interface do formulário deve ser exibida perfeitamente e sem distorções cromáticas ou de contraste tanto no tema Light quanto no tema Dark, utilizando exclusivamente os tokens semânticos de cores.
* `[ ]` O backend Go deve validar o formato do e-mail e recusar requisições onde o arquivo de imagem ultrapasse o limite de tamanho estipulado ou possua extensão não reconhecida como mídia visual.
* `[ ]` Caso o e-mail informado já exista no sistema ou no Keycloak, a API deve retornar um erro RFC 7807 com status 409, e o frontend deve exibir a mensagem amigável correspondente na tela sem deslogar ou quebrar o fluxo.
* `[ ]` O registro do usuário no banco de dados deve salvar a flag de e-mail não validado como verdadeira por padrão.
* `[ ]` A imagem enviada deve ser salva no MinIO estritamente com a extensão e codificação interna em formato AVIF.

---

## 8. Plano de Testes (Test Plan)

### Backend

* **Cenários de Teste Unitário (Service):**
* Validar comportamento de sucesso chamando o Keycloak client mockado, gravando no Postgres mockado e retornando a entidade populada corretamente.
* Validar fluxo de falha de persistência no Postgres acionando a rotina de exclusão compensatória (rollback lógico) no Keycloak.


* **Cenários de Teste de Integração (Handler):**
* Submeter requisição com payload inválido ou sem arquivo e verificar resposta com código 400 e estrutura RFC 7807 preenchida.



### Frontend

* **Fluxo de Teste Manual / E2E:**
* Acessar a rota `/auth/register` no tema Light, preencher todos os campos com dados válidos, arrastar uma imagem PNG de teste para a área do avatar e submeter. Garantir redirecionamento ou mensagem de sucesso na tela.
* Alterar a flag global do sistema para o tema Dark e repetir o processo visualizando se os inputs, bordas e textos de placeholder mudam de cor conforme as variáveis semânticas do arquivo de tokens.



---

## 9. Contexto Final da IA (AI Final Context Execution)

Para implementar esta funcionalidade, o desenvolvedor ou a IA de codificação deverá focar nos seguintes caminhos de arquivos dentro do monorepo:

1. **Frontend:**
* `frontend/src/styles/_tokens.scss`: Verificar se os tokens de input e bordas atendem a variação Dark/Light.
* `frontend/src/app/auth/register/page.tsx`: Componente de página principal do formulário de cadastro.
* `frontend/src/app/auth/register/register.module.scss`: Estilização local da página usando exclusivamente variáveis declaradas.
* `frontend/src/services/auth.ts`: Função de integração para encapsular o disparo do formulário `multipart/form-data` para a API.


2. **Backend:**
* `backend/internal/module/user/handler/register_handler.go`: Handler HTTP para capturar e validar a requisição do formulário.
* `backend/internal/module/user/service/register_service.go`: Orquestração de negócio (Chamada Keycloak -> Compressão de Imagem -> Upload MinIO -> Escrita Postgres com transação).
* `backend/internal/module/user/repository/user_repository.go`: Métodos GORM de persistência com suporte a transações recebidas por contexto.



**Ordem de Implementação Recomendada:** Começar pela criação do cliente administrativo do Keycloak e métodos de service no backend Go, seguido pelo Handler HTTP e testes unitários correspondentes. Por fim, implementar a tela e service no frontend Next.js acoplada aos tokens de estilo.
