# Tech Spec / SDD: Indexação e Busca de Candidatos Otimizada com Redis

**Data:** 03/07/2026

**Escopo:** Backend e Infraestrutura

**Módulos:** match, user, cache

**Prioridade sugerida:** Alta

---

## 1. Contexto e Problema (Context & Problem Statement)

No modelo atual do **JobMatch**, a triagem automatizada (fase 1 — prematch) é executada carregando todos os IDs de candidatos cadastrados do banco de dados, buscando individualmente suas experiências e calculando o tempo líquido de tecnologia na memória em tempo de execução (`ScreenJob`). 

Embora funcione para um número reduzido de registros, esta abordagem escala como $O(N \times E)$, onde $N$ é o número de candidatos e $E$ o número médio de experiências. Sob alta carga (milhares de candidatos e vagas), esse fluxo causará gargalos graves de CPU e banco de dados relacional. 

Para resolver este gargalo, precisamos mover o cálculo de experiência líquida para o momento em que o candidato atualiza seu perfil, indexando esses dados consolidados no **Redis** (usando Hashes e Sorted Sets). Quando uma nova vaga for publicada, o sistema poderá filtrar de forma extremamente rápida quais candidatos atendem aos requisitos mínimos, eliminando consultas N+1 e cálculos repetitivos.

---

## 2. Objetivos (Goals)

* Indexar o tempo de experiência líquida consolidada de cada tecnologia do candidato no Redis no momento de salvamento do perfil.
* Otimizar a rotina de triagem automatizada (`ScreenJob`) para que utilize consultas diretas no Redis em vez de computar tudo em tempo de execução com queries de banco GORM.
* Criar uma estrutura de dados no Redis para expor filtros rápidos aos recrutadores (como filtrar candidatos por tempo mínimo de tecnologia, localização ou faixa salarial).

---

## 3. Proposta de Solução (Proposed Solution)

### 3.1. Estrutura de Indexação no Redis

Para cada candidato que atualiza suas experiências, salvaremos um Hash no Redis contendo a consolidação de suas métricas líquidas:

* **Chave do Hash:** `candidate:index:<user_id>`
* **Campos:**
  - `first_name`, `last_name`, `avatar_url` (para montagem rápida do card).
  - `tech:<tech_name>` (valor float correspondente aos meses de experiência líquida).
  - `work_model` (modalidade de trabalho preferida).
  - `salary_min` (pretensão salarial).

Para realizar buscas rápidas de candidatos que possuem uma determinada tecnologia, usaremos um **Sorted Set** (ZSET) por tecnologia:

* **Chave do ZSET:** `tech:candidates:<tech_name>`
* **Score:** Meses líquidos de experiência.
* **Member:** `<user_id>`

### 3.2. Fluxo de Atualização (Write-through Cache/Index)

1. O candidato salva o perfil ([backend/internal/module/user/service/profile_service.go](file:///home/ricardo/Desktop/job-match/backend/internal/module/user/service/profile_service.go)).
2. O sistema calcula a experiência líquida atualizada.
3. Além de salvar no Postgres, o backend dispara uma rotina assíncrona ou em lote para atualizar os índices no Redis:
   - Limpa as chaves antigas de ZSET do usuário.
   - Escreve no Hash `candidate:index:<user_id>`.
   - Adiciona o ID do candidato nos ZSETs correspondentes `tech:candidates:<tech_name>` com o score da quantidade de meses.

### 3.3. Nova Lógica de Triagem (`ScreenJob` com Redis)

Quando a vaga for publicada:
1. O backend busca os requisitos mínimos da vaga (ex: Go >= 12 meses, React >= 6 meses).
2. Para cada tecnologia requerida, o backend consulta o Redis usando `ZRANGEBYSCORE tech:candidates:<tech_name> <meses_minimos> +inf`.
3. Faz a interseção dos IDs de candidatos resultantes (caso a vaga exija mais de uma stack) ou calcula o score final batendo diretamente nos hashes no Redis.
4. Insere no PostgreSQL apenas os registros do funil de match (`JobMatch`) dos candidatos que atingiram o score mínimo.

```
[Perfil Atualizado] 
       │
       ├─► Calcula Experiência Líquida
       ├─► Escreve no Postgres (tabelas de experiências)
       └─► Atualiza Redis (Sorted Set: tech:candidates:Go -> Score: 18, Member: user-123)

[Publicação de Vaga (Requisito: Go >= 12m)]
       │
       ├─► Redis: ZRANGEBYSCORE tech:candidates:Go 12 +inf ────► Retorna [user-123]
       └─► Insere na tabela 'job_matches' como prematched
```

---

## 4. Modelo de Dados (Data Model)

A migração de banco não é necessária, pois as estruturas serão gerenciadas no Redis.
Para o Postgres, a tabela `job_matches` continua atuando como a persistência do funil de match.

---

## 5. Contrato de API (API Contract)

Sem novos endpoints externos expostos. A integração é puramente interna na camada de infraestrutura (`cache`) e nos serviços de `match` e `user`.

---

## 6. Impacto e Riscos (Impact & Risks)

* **Dessincronização de Cache:** Se a escrita no Redis falhar, a triagem continuará utilizando dados antigos.
  - *Mitigação:* Usar transações atômicas locais e implementar um comando administrativo (`make reindex-redis`) que reconstrói os ZSETs do Redis lendo o banco relacional completo.
* **Consumo de Memória no Redis:** O Redis armazena dados em memória RAM. Armazenar milhares de perfis pode encarecer a infra.
  - *Mitigação:* Guardar no hash apenas dados mínimos estruturados para a triagem. Detalhes completos do perfil continuam sendo buscados no PostgreSQL ou via cache pontual.

---

## 7. Critérios de Aceite (Acceptance Criteria)

* `[ ]` Atualizar o perfil do candidato deve atualizar o Hash e os Sorted Sets correspondentes no Redis em menos de 100ms.
* `[ ]` O método `ScreenJob` deve rodar sem fazer queries N+1 no banco relacional para extrair experiências dos candidatos.
* `[ ]` Candidatos que tenham o tempo líquido reduzido (por exclusão de experiência) devem ter seus scores atualizados ou removidos dos ZSETs do Redis.
* `[ ]` Um script/comando CLI de reindexação total deve ser fornecido para restaurar o estado do Redis a partir do PostgreSQL.

---

## 8. Plano de Testes (Test Plan)

* **Teste de Integração (Redis Cache):**
  - Escrever um teste que cadastra 3 candidatos com tempos variados de Go.
  - Verificar se a consulta ZRANGEBYSCORE retorna a ordenação e filtros corretos.
  - Publicar uma vaga e certificar-se de que a triagem local utiliza a lógica otimizada e insere apenas os IDs corretos.
