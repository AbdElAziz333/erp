# docker commands

up:
	docker compose up
down:
	docker compose down
clear:
	docker compose down -v

up-infra:
	docker compose -f docker-compose.infra.yaml up
down-infra:
	docker compose -f docker-compose.infra.yaml down
clear-infra:
	docker compose -f docker-compose.infra.yaml down -v

build:
	docker compose build auth-service