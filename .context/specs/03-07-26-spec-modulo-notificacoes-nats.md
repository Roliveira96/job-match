# Tech Spec / SDD: Módulo de Notificações (NATS JetStream & Mailpit)

**Data:** 03/07/2026

**Escopo:** Backend e Infraestrutura

**Módulos:** notification

**Prioridade sugerida:** Alta

---

## 1. Contexto e Problema (Context & Problem Statement)

Atualmente, o ecossistema do **JobMatch** realiza operações cruciais (como registro de usuário e match de vagas) sem fornecer feedbacks imediatos e assíncronos fora da interface do usuário (ex: e-mails de confirmação e alertas de match). Para manter os usuários engajados e informados, precisamos de um serviço desacoplado de envio de notificações.

O envio síncrono de e-mails durante requisições HTTP introduz latência indesejada e riscos de indisponibilidade se o provedor de e-mail falhar. A proposta é utilizar o **NATS JetStream** (já integrado na nossa infraestrutura) como um barramento de mensageria assíncrona. Assim, os módulos de negócio apenas publicam eventos leves no NATS, e um worker dedicado consome esses eventos para disparar e-mails via SMTP utilizando o **Mailpit** (já configurado no Docker Compose).

---

## 2. Objetivos (Goals)

* Criar um novo módulo backend `notification` que atua como um worker em background.
* Configurar e escutar tópicos específicos no NATS JetStream:
  - `jobmatch.user.registered`: Dispara e-mail de boas-vindas e verificação de e-mail.
  - `jobmatch.match.created`: Notifica o candidato e a empresa sobre o match mútuo.
* Encapsular o envio de e-mails através de SMTP apontando para a instância local do **Mailpit** (porta 1025).
* Garantir resiliência no processamento com tentativas de reenvio (*retry*) automáticas gerenciadas pelas políticas de ACK do JetStream.

---

## 3. Proposta de Solução (Proposed Solution)

### 3.1. Arquitetura do Worker (Backend Go)

Criaremos um novo módulo sob [backend/internal/module/notification/](file:///home/ricardo/Desktop/job-match/backend/internal/module/notification/) contendo:
* **domain/:** Estrutura dos payloads de e-mail e templates HTML/texto simples.
* **service/:** Serviço de e-mail (`EmailService`) que sabe como conectar ao SMTP do Mailpit e enviar a mensagem.
* **worker/:** Assinante do NATS JetStream (`NotificationWorker`) que inicia no bootstrap do servidor e consome continuamente as mensagens do Stream.

No arquivo [backend/cmd/server/main.go](file:///home/ricardo/Desktop/job-match/backend/cmd/server/main.go), inicializaremos o `NotificationWorker` rodando em uma goroutine separada, recebendo as dependências de NATS e SMTP.

```
+------------------+         Publica Evento         +--------------------+
|   User / Match   | -----------------------------> |   NATS JetStream   |
|     Modules      |   (Ex: user.registered)        +--------------------+
+------------------+                                          |
                                                              | Consome
                                                              v
+------------------+           Envia SMTP           +--------------------+
|     Mailpit      | <----------------------------- | NotificationWorker |
|  (SMTP Port 1025)|                                +--------------------+
+------------------+
```

### 3.2. Mecanismo de Mensageria e Conexão SMTP

* **NATS Stream:** Configurar o Stream chamado `NOTIFICATIONS` com subjects `jobmatch.*`.
* **Consumer:** Criar um consumer durável (*Durable Consumer*) chamado `notification-worker` para garantir a entrega *at-least-once*.
* **SMTP Client:** Utilizar a biblioteca padrão do Go `net/smtp` ou uma biblioteca leve de e-mail (ex: `github.com/jordan-wright/email`) configurada com os parâmetros do Mailpit:
  - SMTP_HOST: `localhost` (ou o nome do serviço no Docker `mailpit`)
  - SMTP_PORT: `1025`
  - Sem autenticação requerida em ambiente de desenvolvimento.

---

## 4. Modelo de Dados (Data Model)

Este módulo não possui persistência própria em banco de dados relacional. Ele processa mensagens efêmeras e as envia. No entanto, os payloads das mensagens publicadas no NATS devem seguir esquemas de dados estritos em JSON:

### Payload `jobmatch.user.registered`
```json
{
  "user_id": "01907b8b-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
  "first_name": "Ricardo",
  "email": "candidato@email.com",
  "verification_token": "token-seguro-uuid"
}
```

### Payload `jobmatch.match.created`
```json
{
  "match_id": "01907b8c-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
  "candidate_name": "Ricardo Oliveira",
  "candidate_email": "candidato@email.com",
  "company_name": "Tech Corp",
  "company_email": "recrutador@techcorp.com",
  "job_title": "Backend Engineer Go"
}
```

---

## 5. Integração com NATS e Mailpit (API / Event Contract)

### Eventos Publicados
- `jobmatch.user.registered`: Publicado pelo `RegisterService` após a criação bem-sucedida do usuário.
- `jobmatch.match.created`: Publicado pelo `MatchService` quando o status do match muda para `matched`.

### Configurações de SMTP (.env)
```env
SMTP_HOST=localhost
SMTP_PORT=1025
SMTP_FROM=noreply@jobmatch.com
```

---

## 6. Impacto e Riscos (Impact & Risks)

* **Falha no Envio de E-mail (Serviço SMTP fora do ar):** Se o Mailpit/SMTP falhar, o worker não deve dar ACK na mensagem do NATS.
  - *Mitigação:* Configurar a entrega do JetStream com `AckWait` de 30 segundos e limite de tentativas (*MaxDeliver*). Caso falhe, a mensagem voltará para a fila e será reprocessada após o timeout.
* **Sobrecarga de Conexões SMTP:** Abertura e fechamento frequente de conexões SMTP sob alta carga.
  - *Mitigação:* Usar um pool de conexões simples ou limitar a concorrência de goroutines processando e-mails simultaneamente.

---

## 7. Critérios de Aceite (Acceptance Criteria)

* `[ ]` O worker do NATS deve subir com sucesso junto com a API do backend sem travar a thread principal.
* `[ ]` Ao registrar um novo usuário, o evento `jobmatch.user.registered` deve ser publicado no NATS JetStream.
* `[ ]` O worker deve consumir o evento de registro e disparar um e-mail de boas-vindas em formato HTML para a caixa do usuário no Mailpit.
* `[ ]` Ao ocorrer um match mútuo, dois e-mails devem ser enviados: um para o candidato (parabenizando pelo match) e outro para a empresa (fornecendo os detalhes de contato do candidato).
* `[ ]` Falhas de conexão SMTP não devem causar perda de mensagens (garantido por NATS JetStream ACKs).

---

## 8. Plano de Testes (Test Plan)

* **Testes de Integração:**
  - Mockar o cliente SMTP no worker para validar se as funções de parse de template HTML e processamento de eventos do NATS respondem corretamente.
* **Smoke E2E Test:**
  - Subir a infraestrutura (`make up-infra`).
  - Executar o backend e frontend.
  - Realizar um cadastro de usuário na tela `/auth/register`.
  - Abrir o painel do Mailpit (`http://localhost:8025`) e verificar se o e-mail de boas-vindas foi recebido contendo o nome correto e o link de verificação.
