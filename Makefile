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
	docker compose build api-gateway auth-service inventory-service sales-service finance-service

# migrate commands

migrate-auth:
	migrate -path auth-service/internal/database/migrations -database "postgres://erp:erp333@localhost:5432/auth?sslmode=disable" up

migrate-inventory:
	migrate -path ./inventory-service/internal/database/migrations -database "postgres://erp:erp333@localhost:5432/inventory?sslmode=disable" up

migrate-sales:
	migrate -path ./sales-service/internal/database/migrations -database "postgres://erp:erp333@localhost:5432/sales?sslmode=disable" up

migrate-finance:
	migrate -path ./finance-service/internal/database/migrations -database "postgres://erp:erp333@localhost:5432/finance?sslmode=disable" up


# go commands