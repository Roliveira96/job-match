.PHONY: up down logs migrate migrate-info dev-backend dev-frontend build-backend build-frontend test-backend lint-backend

# ── Infraestrutura ─────────────────────────────────────────────────────────────
up:
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f

# sobe tudo exceto o flyway (migrations manuais)
up-infra:
	docker compose up -d postgres redis nats minio keycloak mailpit

# ── Migrations ─────────────────────────────────────────────────────────────────
migrate:
	docker compose run --rm flyway migrate

migrate-info:
	docker compose run --rm flyway info

migrate-repair:
	docker compose run --rm flyway repair

# ── Backend ────────────────────────────────────────────────────────────────────
dev-backend:
	cd backend && go run ./cmd/server/...

build-backend:
	cd backend && go build -o ../dist/api ./cmd/server/...

test-backend:
	cd backend && go test ./... -v -race

lint-backend:
	cd backend && golangci-lint run ./...

# ── Frontend ───────────────────────────────────────────────────────────────────
install-frontend:
	cd frontend && npm install

dev-frontend:
	cd frontend && npm run dev

build-frontend:
	cd frontend && npm run build

# ── Setup inicial ──────────────────────────────────────────────────────────────
setup:
	@echo "Subindo infraestrutura..."
	$(MAKE) up-infra
	@echo "Aguardando Postgres ficar pronto..."
	@until docker exec job-match-postgres pg_isready -U jobmatch; do sleep 2; done
	@echo "Executando migrations..."
	$(MAKE) migrate
	@echo "Instalando dependências do frontend..."
	$(MAKE) install-frontend
	@echo "Setup concluído! Use 'make dev-backend' e 'make dev-frontend' para iniciar."
