30-06-26-spec-perfil-publico-configuracao.md

# Tech Spec / SDD: Configuração do Perfil Público do Candidato

**Data:** 30/06/2026

**Escopo:** Ambos

**Módulo:** user

**Contexto de Tela:** `/app/profile/settings`

**Prioridade sugerida:** Alta

---

## 1. Contexto e Problema (Context & Problem Statement)

A proposta de valor central do JobMatch baseia-se no conceito de Identidade Única (Hub de Perfil Público), onde o candidato centraliza seu histórico profissional líquido e suas competências em uma URL indexável. No cenário atual, após realizar o cadastro e a autenticação, o usuário não possui uma interface ou os mecanismos de retaguarda necessários para alimentar essas informações estruturadas.

Sem uma tela de gerenciamento de perfil público, o ecossistema é incapaz de calcular o tempo real de experiência em tecnologias ou alimentar o mecanismo de busca e funil automatizado de vagas. É crítico fornecer um ambiente onde o usuário possa atualizar seus dados profissionais, adicionar links de portfólio e gerenciar seu histórico técnico por períodos fechados.

## 2. Objetivos (Goals)

* Desenvolver a interface privada de configuração do perfil público, acessível apenas para usuários autenticados.
* Permitir a edição de dados complementares como bio, título profissional e links externos (GitHub, LinkedIn, Portfólio).
* Implementar o gerenciamento dinâmico de blocos de histórico profissional (Empresa, cargo, data de início, data de término e tecnologias utilizadas).
* Garantir o tratamento transacional no backend para a persistência em lote do histórico profissional e das competências vinculadas.
* Refletir as atualizações instantaneamente no cache de alta performance para manter a API pública do perfil otimizada.

---

## 3. Proposta de Solução (Proposed Solution)

### 3.1. Frontend (Next.js & SCSS Modules)

A interface será hospedada em uma rota autenticada e protegida do ecossistema do Next.js.

* **Componentes e Dinâmica de Tela:** A página será dividida em seções lógicas: Informações Gerais (Bio e Links) e Histórico Profissional. A seção de histórico operará como um formulário dinâmico baseado em listas, permitindo ao usuário adicionar, remover ou editar múltiplos blocos de experiências profissionais em tempo real.
* **Seleção de Tecnologias:** Dentro de cada bloco de experiência, haverá um componente de seleção múltipla (*multi-select* com busca) para vincular quais tecnologias foram utilizadas naquele período específico.
* **Comunicação com a API:** Todas as modificações serão consolidadas em uma estrutura de dados unificada e enviadas através de um service do frontend para a API em Go. Os cookies de autenticação (`HttpOnly`) serão anexados automaticamente pelo navegador nas requisições.
* **Estilização e Acessibilidade:** O layout utilizará grids e flexbox estruturados via SCSS Modules. Cores de foco, fundos de cards de histórico e botões de ação de remoção utilizarão estritamente as propriedades mapeadas em `_tokens.scss`. O seletor `[data-theme="dark"]` aplicará a inversão visual de contraste de forma nativa e sem cintilação.

### 3.2. Backend (Go — Camada de Módulo/Service)

O processamento das atualizações de perfil exigirá uma coordenação rigorosa entre validação de dados, persistência relacional e invalidação de cache.

* **Validação no Handler:** O Handler receberá o payload contendo as informações gerais e a lista do histórico profissional. Ele validará se as datas de término são posteriores às datas de início e se não há campos textuais obrigatórios vazios antes de encaminhar ao Service.
* **Transação Relacional (DDD-lite):** O Service executará as operações de persistência utilizando o padrão transacional `.WithTx(tx)`. Como o histórico profissional pode envolver inserções, atualizações e exclusões em lote, a estratégia será limpar os registros de histórico e competências anteriores do usuário e reinserir a nova coleção consolidada dentro da mesma transação do GORM, garantindo a consistência e prevenindo estados parciais.
* **Cálculo Líquido de Experiência:** Durante a persistência do histórico por períodos fechados, o Service acionará a rotina de cálculo para consolidar o tempo líquido real de experiência do usuário para cada tecnologia vinculada, desconsiderando hiatos profissionais automáticos.
* **Invalidação e Atualização do Cache (Redis):** Após o commit bem-sucedido no PostgreSQL, o Service disparará um comando para atualizar o JSON consolidado do perfil público no Redis. Isso garante que a API externa que consome a URL pública do candidato responda com os dados atualizados em microssegundos.
* **Tratamento de Erros:** Violações de integridade, falhas de validação de negócios ou problemas de concorrência dispararão o rollback da transação ativa e serão serializados no formato RFC 7807 pelo pacote `customerrors`.

---

## 4. Modelo de Dados (Data Model)

Sem alteração de schema. As operações serão realizadas sobre as tabelas existentes de perfis, experiências profissionais e tabelas de junção de competências/tecnologias mapeadas no schema `project-manager`. As chaves primárias dos novos registros gerados no fluxo de lote seguirão a diretriz obrigatória de geração de UUIDv7 no hook `BeforeCreate`.

---

## 5. Contrato de API (API Contract)

Sem endpoints novos com payloads de dados brutos ou formatos JSON detalhados aqui. A spec valida a criação de rotas privadas de mutação (ex: `PUT`) no backend Go para atualização do perfil e do bloco de experiências profissionais. O sucesso da operação retorna o código HTTP 200 OK com o perfil atualizado, enquanto falhas de negócio ou validação de cronologia de datas seguem o padrão estruturado de erros RFC 7807.

---

## 6. Impacto e Riscos (Impact & Risks)

* **Risco de Concorrência e Sobrecarga no Banco:** A estratégia de remoção e reinserção em lote do histórico profissional pode causar contenção de locks na tabela se o mesmo usuário submeter o formulário consecutivamente de forma muito rápida.
* *Mitigação:* O frontend deve desabilitar completamente o botão de salvar assim que o primeiro clique for registrado, aplicando um estado de loading visual até que a resposta da API retorne. No backend, a transação deve possuir um timeout curto e rígido.


* **Inconsistência entre Banco e Cache:** Se a escrita no Postgres tiver sucesso, mas a atualização no Redis falhar, a URL pública exibirá dados obsoletos.
* *Mitigação:* Isolar a escrita do Redis após o commit do banco. Caso a atualização do Redis falhe, registrar o log de erro crítico e forçar a deleção da chave antiga (evaporar o cache) para que a próxima leitura na API pública seja obrigada a consultar o Postgres e reidratar o Redis.



---

## 7. Critérios de Aceite (Acceptance Criteria)

* `[ ]` Somente usuários autenticados e cujos tokens sejam validados pelo BFF podem acessar e salvar alterações nesta rota.
* `[ ]` O sistema deve recusar o salvamento se qualquer bloco de histórico profissional possuir a data de término anterior à data de início.
* `[ ]` As tecnologias selecionadas em cada experiência profissional devem ser validadas contra a lista de tecnologias permitidas pelo ecossistema.
* `[ ]` Toda a operação de atualização do perfil, histórico profissional e competências deve ser atômica; qualquer erro em um dos blocos deve anular as alterações dos outros.
* `[ ]` Após o retorno de sucesso da API, os novos dados devem ficar imediatamente disponíveis para a API de consulta pública via Redis.
* `[ ]` Os formulários dinâmicos, campos de seleção múltipla e inputs devem respeitar a paleta de cores semântica global, adaptando-se sem distorções visuais entre os temas Light e Dark.

---

## 8. Plano de Testes (Test Plan)

### Backend

* **Cenários de Teste Unitário (Service):**
* Fornecer um payload válido de perfil e histórico, garantindo que o fluxo execute a transação, calcule o tempo líquido das stacks e chame a atualização do cache no Redis.
* Fornecer um histórico com cronologia de datas invertida e garantir que o Service barre a operação com um erro de negócio antes de abrir a transação do banco.


* **Cenários de Teste de Integração (Handler):**
* Disparar uma requisição para o endpoint de atualização sem o cookie de sessão ativo e verificar se o sistema bloqueia o acesso com o status 401 Unauthorized.



### Frontend

* **Fluxo de Teste Manual / E2E:**
* Entrar na rota `/app/profile/settings` no modo Dark, modificar o texto da bio, clicar em "Adicionar Experiência", preencher os campos de uma empresa fictícia, selecionar três tecnologias no componente de busca e clicar em salvar. Atentar se o loading bloqueia a tela e se a mensagem de sucesso é exibida.
* Verificar visualmente se a listagem dinâmica de histórico mantém a consistência de cores de contraste e legibilidade das tags de tecnologia em ambos os temas.



---

## 9. Contexto Final da IA (AI Final Context Execution)

Para a implementação desta especificação do Hub de Perfil Público, os seguintes arquivos e pacotes devem ser criados ou modificados:

1. **Frontend:**
* `frontend/src/app/app/profile/settings/page.tsx`: Página contendo a interface e os formulários de configuração do perfil.
* `frontend/src/app/app/profile/settings/settings.module.scss`: Estilos SCSS locais para estruturação das seções e dos cards dinâmicos.
* `frontend/src/components/TechSelect/TechSelect.tsx`: Componente reutilizável de seleção múltipla de tecnologias para os blocos de histórico.
* `frontend/src/services/profile.ts`: Funções de comunicação HTTP para envio das mutações de perfil ao backend.


2. **Backend:**
* `backend/internal/module/user/handler/profile_handler.go`: Handler HTTP responsável pelas rotas privadas de mutação do perfil do usuário autenticado.
* `backend/internal/module/user/service/profile_service.go`: Camada contendo a lógica de negócio de atualização em lote, chamada às rotas de cálculo de tempo líquido e invalidação do cache do Redis.
* `backend/internal/module/user/repository/profile_repository.go`: Extensão dos métodos do GORM para gerenciar a deleção e reinserção do histórico no schema `project-manager`.



**Ordem de Implementação Recomendada:** Estruturar primeiro o repositório e as rotas transacionais no backend Go, validando a lógica de atualização em bloco. Na sequência, implementar as chamadas de invalidação do Redis. Por fim, desenvolver o componente de seleção múltipla e o formulário dinâmico no frontend Next.js acoplado aos estilos semânticos.
