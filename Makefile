.PHONY: help up down logs logs-all ps build rebuild restart clean check \
        shell-gateway shell-auth shell-catalog shell-meal shell-analytics \
        db-shell mongo-shell redis-shell kafka-shell

# Docker Compose command
COMPOSE_CMD := docker compose
COMPOSE_FILE := docker-compose.yml

help: ## Show available commands
	@echo "Meal Tracker - Makefile"
	@echo ""
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "%-20s %s\n", $$1, $$2}'

up: ## Start all services in detached mode
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) up -d

down: ## Stop all services
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) down --remove-orphans

ps: ## Show services status
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) ps

logs: ## Follow gateway logs
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) logs -f gateway-service

logs-all: ## Follow logs for all services
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) logs -f

build: ## Build images
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) build

rebuild: ## Rebuild images without cache
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) build --no-cache

restart: ## Restart all services
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) down --remove-orphans
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) up -d

clean: ## Remove containers, volumes, and local images
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) down -v --rmi local --remove-orphans

check: ## Quick checks for key endpoints and infra ports
	@echo "Checking gateway..."
	@curl -fsS http://localhost:8080 >/dev/null && echo "Gateway: OK (:8080)" || echo "Gateway: unavailable"
	@echo "Checking auth..."
	@curl -fsS http://localhost:8081 >/dev/null && echo "Auth: OK (:8081)" || echo "Auth: unavailable"
	@echo "Checking catalog..."
	@curl -fsS http://localhost:8082 >/dev/null && echo "Catalog: OK (:8082)" || echo "Catalog: unavailable"
	@echo "Checking meal..."
	@curl -fsS http://localhost:8083 >/dev/null && echo "Meal: OK (:8083)" || echo "Meal: unavailable"
	@echo "Checking analytics..."
	@curl -fsS http://localhost:8084 >/dev/null && echo "Analytics: OK (:8084)" || echo "Analytics: unavailable"
	@echo "Checking Prometheus..."
	@curl -fsS http://localhost:9090/-/ready >/dev/null && echo "Prometheus: OK (:9090)" || echo "Prometheus: unavailable"
	@echo "Checking Grafana..."
	@curl -fsS http://localhost:3000/api/health >/dev/null && echo "Grafana: OK (:3000)" || echo "Grafana: unavailable"
	@echo "Checking infra containers state..."
	@$(COMPOSE_CMD) -f $(COMPOSE_FILE) ps postgres mongo redis redpanda

shell-gateway: ## Open shell in gateway-service container
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) exec gateway-service sh

shell-auth: ## Open shell in auth-service container
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) exec auth-service sh

shell-catalog: ## Open shell in catalog-service container
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) exec catalog-service sh

shell-meal: ## Open shell in meal-service container
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) exec meal-service sh

shell-analytics: ## Open shell in analytics-service container
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) exec analytics-service sh

db-shell: ## Open psql shell in postgres container
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) exec postgres psql -U postgres

mongo-shell: ## Open mongosh in mongo container
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) exec mongo mongosh

redis-shell: ## Open redis-cli in redis container
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) exec redis redis-cli

kafka-shell: ## Open shell in redpanda container
	$(COMPOSE_CMD) -f $(COMPOSE_FILE) exec redpanda sh
