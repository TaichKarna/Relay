COMPOSE_FILE = docker-compose/docker-compose.yml
ENV_FILE = .env

up:
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) up -d

down:
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) down

logs:
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) logs -f

reset:
	docker compose -f $(COMPOSE_FILE) --env-file $(ENV_FILE) down -v
