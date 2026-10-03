# Workflow de Desenvolvimento e Arquitetura: JobMatch

Este documento define o processo de desenvolvimento e ciclo de vida de novas funcionalidades e melhorias no ecossistema do **JobMatch**. O objetivo é garantir consistência arquitetural, rastreabilidade e qualidade nas implementações tanto do Backend (Go) quanto do Frontend (Next.js).

---

## 1. Organização do Diretório `.context`

O diretório [.context](file:///home/ricardo/Desktop/job-match/.context/) funciona como a base de conhecimento de engenharia do projeto. A estrutura de arquivos é a seguinte:

- [.context/workflow.md](file:///home/ricardo/Desktop/job-match/.context/workflow.md): Este arquivo explicativo do fluxo de trabalho.
- [.context/specs/](file:///home/ricardo/Desktop/job-match/.context/specs/): Diretório contendo todas as Especificações Técnicas (Tech Specs / Software Design Documents - SDDs).

---

## 2. Ciclo de Vida de uma Feature (Workflow)

Todo desenvolvimento de funcionalidade ou melhoria de média/grande complexidade deve seguir rigorosamente as 5 etapas abaixo:

### Etapa 1: Concepção & Criação da Spec
Antes de iniciar qualquer código, crie um arquivo de especificação técnica dentro de [.context/specs/](file:///home/ricardo/Desktop/job-match/.context/specs/).
- **Convenção de Nome:** `DD-MM-YY-spec-[nome-da-feature].md` (ex: `03-07-26-spec-modulo-notificacoes-nats.md`).
- **Idioma:** Português (padrão do projeto).
- **Template Padrão:** A spec deve conter as seguintes seções estruturadas:
  1. **Contexto e Problema:** Descrição clara da necessidade ou dor.
  2. **Objetivos:** Metas específicas que a feature deve atingir.
  3. **Proposta de Solução:** Detalhamento lógico, de infraestrutura e de arquitetura (Go + Next.js).
  4. **Modelo de Dados:** Definição de tabelas, índices e relações no schema `project-manager`.
  5. **Contrato de API:** Definição de endpoints, payloads e responses HTTP.
  6. **Impacto e Riscos:** Possíveis problemas de performance, concorrência e respectivas mitigações.
  7. **Critérios de Aceite:** Lista de verificação do que caracteriza a conclusão.
  8. **Plano de Testes:** Estratégia de testes unitários, integração e Smoke E2E.
  9. **Contexto Final da IA:** Mapeamento de arquivos a serem criados/alterados para guiar o agente de codificação.

### Etapa 2: Revisão & Alinhamento
A spec deve ser apresentada ao time ou à IA para revisão. Ajustes arquiteturais ou simplificações de escopo devem ser feitos diretamente no arquivo da spec antes de iniciar o código.

### Etapa 3: Implementação Incremental
A implementação deve seguir uma ordem de baixo para cima (bottom-up) para evitar retrabalho e facilitar os testes:
1. **Banco de Dados:** Criação de arquivos de migração seguindo o padrão Flyway `Vx__nome.sql` em [migrations/](file:///home/ricardo/Desktop/job-match/migrations/).
2. **Infraestrutura:** Atualização ou criação de drivers/clientes de serviços (Redis, MinIO, NATS, Keycloak) em `backend/internal/infra/`.
3. **Camada de Domínio:** Definição de entidades e regras de negócio puras em `backend/internal/module/{modulo}/domain/`.
4. **Camada de Repositório:** Interfaces e implementações GORM em `backend/internal/module/{modulo}/repository/`.
5. **Camada de Service:** Casos de uso de negócio em `backend/internal/module/{modulo}/service/`.
6. **Camada de Handler & Roteamento:** Handlers HTTP Gin em `backend/internal/module/{modulo}/handler/` e registros de rotas em [backend/internal/router/router.go](file:///home/ricardo/Desktop/job-match/backend/internal/router/router.go).
7. **Integração de Frontend:** Definição das chamadas de API em `frontend/src/services/` e gerenciamento de estado no Zustand.
8. **Componentes & Telas:** Criação ou modificação de componentes e páginas no Next.js (`frontend/src/app/` e `frontend/src/components/`).

### Etapa 4: Testes e Validação
- Executar os testes unitários do backend: `make test-backend`.
- Executar os testes manuais ou E2E definidos no Plano de Testes da Spec.
- Garantir conformidade visual utilizando exclusivamente os tokens semânticos de CSS de `frontend/src/styles/_tokens.scss`.

### Etapa 5: Atualização de Status
Uma vez validada a funcionalidade, atualize a tabela de módulos em [README.md](file:///home/ricardo/Desktop/job-match/README.md) e [CLAUDE.md](file:///home/ricardo/Desktop/job-match/CLAUDE.md) marcando o status como concluído (ex: `✅`).

---

## 3. Padrões de Desenvolvimento Críticos

Ao codificar, sempre respeite as convenções descritas em [CLAUDE.md](file:///home/ricardo/Desktop/job-match/CLAUDE.md):
- **Erros no Backend:** Devem seguir o padrão RFC 7807 via pacote `pkg/customerrors`.
- **IDs no Backend:** Devem ser baseados em **UUIDv7** (ordenáveis cronologicamente).
- **Estilos no Frontend:** Utilizar SCSS Modules e variáveis CSS provenientes de `_tokens.scss`.
- **Rollbacks lógicos:** Garantir compensações em caso de falha de transações distribuídas (ex: apagar usuário no Keycloak se a transação do banco PostgreSQL falhar).
