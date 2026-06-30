Com base em todas as definições que estruturamos, preparei o documento de especificação funcional e arquitetural do **JobMatch**. Este documento foi desenhado para detalhar a visão do produto, as dores de mercado que ele soluciona e a fundamentação técnica das tecnologias escolhidas para a infraestrutura, sem a inclusão de código.

---

# Documento de Arquitetura Fundamental: JobMatch

## 1. Visão Geral do Produto

O **JobMatch** é uma plataforma e protocolo open-source de recrutamento técnico desenhado para inverter o fluxo tradicional de contratação. O objetivo principal é eliminar a fadiga e o preenchimento repetitivo de formulários por parte dos candidatos, ao mesmo tempo em que reduz o tempo de triagem manual gasto pelos recrutadores.

A experiência baseia-se em três pilares fundamentais:

* **Identidade Única (Hub de Perfil Público):** O candidato centraliza suas informações (dados pessoais não-sigilosos, histórico profissional por períodos, competências, links de portfólio e projetos integrados do GitHub) em uma URL pública e indexável. Essa estrutura funciona como um currículo universal dinâmico e expõe uma API que permite que os dados sejam consumidos e integrados por outras plataformas.
* **Mecânica de Funil Automatizado (Fase 1 - Triagem Geral):** As empresas cadastram suas vagas estipulando critérios mínimos obrigatórios (faixa salarial, modelo de trabalho, tecnologias exigidas e tempo de experiência líquida). O sistema executa uma varredura automatizada em lote. Os candidatos compatíveis são pré-selecionados e avançam imediatamente para a fase seguinte.
* **Mecânica de Interesse Mútuo (Fase 2 - Tinder das Vagas / Match):** Com os perfis pré-filtrados, a plataforma habilita a dinâmica de "Match". O candidato disponibiliza seu perfil globalmente, e as empresas avaliam os perfis compatíveis que caíram em seu funil. Quando há interesse mútuo (Match), o candidato é movido para uma fila ativa de recrutamento e uma segunda etapa é aberta para coleta de dados adicionais e específicos de contratação (como documentação complementar).

---

## 2. Dores de Mercado Solucionadas

O ecossistema do JobMatch ataca diretamente as falhas operacionais observadas em grandes plataformas de RH como LinkedIn, Gupy, Catho e Glassdoor:

* **Fadiga do Candidato:** Elimina a necessidade de responder repetidamente aos mesmos questionários de qualificação para cada vaga submetida. O perfil é preenchido uma única vez; a senioridade e o tempo de experiência real de cada tecnologia são calculados e mantidos dinamicamente pela plataforma.
* **Problema do Tempo Corrido vs. Hiato Profissional:** Plataformas tradicionais costumam inferir o nível técnico de um profissional baseando-se no ano em que ele iniciou com uma stack. O JobMatch implementa o cálculo por períodos fechados de projetos, computando apenas o tempo líquido real e ignorando intervalos em que o profissional não trabalhou com aquela tecnologia.
* **Sobrecarga do Recrutador:** Substitui a triagem manual de milhares de currículos desestruturados (frequentemente em formatos caóticos de PDF) por um filtro de dados padronizado e indexado de alta performance.

---

## 3. Justificativa e Papel das Stacks na Arquitetura

Para sustentar um modelo de busca instantânea, processamento assíncrono e atualização em tempo real, a infraestrutura fundamental foi definida com as seguintes tecnologias:

### Golang (Go) — Linguagem Core do Ecossistema

Escolhida pela sua altíssima performance, baixo consumo de memória e suporte nativo excepcional à concorrência. O Go será o motor do ecossistema, responsável por gerenciar as requisições na API principal, coordenar a comunicação de microsserviços via mensageria e rodar os algoritmos de cálculo líquido de datas que consolidam o histórico profissional dos candidatos.

### NATS JetStream — Mensageria Baseada em Eventos

O processamento de dados em sistemas de RH pode gerar picos de tráfego intensos (como centenas de candidaturas simultâneas ou varreduras em massa de perfis). O NATS JetStream atuará como o barramento de eventos assíncronos do projeto.

* Quando um perfil é criado ou atualizado, a API dispara um evento rápido e libera o usuário.
* O processamento pesado (sincronização de dados do GitHub, recalculo de métricas de experiência técnica e cruzamento de vagas do funil) ocorre em segundo plano, isolado em Workers focados que consomem essas filas de forma resiliente.
* O NATS também gerenciará a fila de notificações assíncronas, como os disparos de e-mail ao abrir a segunda fase do recrutamento.

### Redis — Cache de Alta Performance e Indexação de Filtros

Para que um modelo de busca dinâmica funcione em larga escala sem sobrecarregar o banco de dados principal, o Redis é peça fundamental.

* **Cache de Perfil:** Ele armazena o JSON consolidado dos perfis públicos, garantindo que o acesso à API externa responda em microsegundos.
* **Estrutura de Dados para Filtros:** O Redis guardará os índices de busca rápida (usando Hashes ou Sorted Sets). Quando um recrutador alterar os filtros na tela (faixa salarial, modalidade ou tempo de stack), a consulta baterá na memória do Redis, entregando resultados instantâneos.

### PostgreSQL — Banco de Dados Relacional Principal

A persistência confiável e de longo prazo da aplicação será gerenciada por um banco de dados relacional. Ele é indispensável devido à natureza estruturada e altamente interconectada dos dados do projeto (relacionamento entre Perfis, Projetos, Empresas, Vagas e o Histórico de Contratos por períodos fechados), além de garantir consistência transacional rígida.

### MinIO — Armazenamento de Objetos Compatível com S3

O sistema precisará lidar com mídias e documentos gerados pelos usuários. O MinIO funcionará como o repositório local e privado de arquivos para o projeto. Ele armazenará de forma segura as fotos de perfil dos candidatos, logotipos das empresas e arquivos anexados opcionalmente (como portfólios ou documentos exigidos na fase final de contratação), simulando perfeitamente os serviços de nuvem industriais de forma totalmente gratuita.

### Monorepo e Docker Compose — Padronização e Orquestração

O projeto será organizado sob a estratégia de Monorepo, mantendo os códigos das aplicações de backend (API e Workers) e do frontend unificados em um único repositório, o que facilita o compartilhamento de contratos de eventos e estruturas de dados. Todo esse ambiente será orquestrado localmente usando o Docker Compose, garantindo que qualquer desenvolvedor consiga subir toda a infraestrutura de serviços distribuídos na máquina local com um único comando.
