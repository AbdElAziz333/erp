ifneq (,$(wildcard .env))
	include .env
	export
endif

# Go Build

build_gateway:
	cd backend/gateway && go build cmd/main.go
build_auth:
	cd backend/auth && go build cmd/main.go
build_finance:
	cd backend/finance && go build cmd/main.go
build_sales:
	cd backend/sales && go build cmd/main.go
build_inventory:
	cd backend/inventory && go build cmd/main.go

# Go Run

run_gateway:
	cd backend/gateway && go run cmd/main.go
run_auth:
	cd backend/auth && go run cmd/main.go
run_finance:
	cd backend/finance && go run cmd/main.go
run_sales:
	cd backend/sales && go run cmd/main.go
run_inventory:
	cd backend/inventory && go run cmd/main.go

run_npm:
	cd frontend && npm run dev

# docker commands

build:
	docker compose build gateway auth inventory sales finance

# migrate commands

migrate_auth:
	cd backend/migrations/auth && goose postgres "host=localhost port=5432 user=${POSTGRES_USER} password=${POSTGRES_PASSWORD} dbname=auth sslmode=disable" up
migrate_inventory:
	cd backend/migrations/inventory && goose postgres "host=localhost port=5432 user=${POSTGRES_USER} password=${POSTGRES_PASSWORD} dbname=inventory sslmode=disable" up
migrate_sales:
	cd backend/migrations/sales && goose postgres "host=localhost port=5432 user=${POSTGRES_USER} password=${POSTGRES_PASSWORD} dbname=sales sslmode=disable" up
migrate_finance:
	cd backend/migrations/finance && goose postgres "host=localhost port=5432 user=${POSTGRES_USER} password=${POSTGRES_PASSWORD} dbname=finance sslmode=disable" up

run_all_migrations: migrate_auth migrate_inventory migrate_sales migrate_finance


# Docker Run

docker_run_gateway:
	docker compose -f docker-compose.yaml up gateway
docker_run_auth:
	docker compose -f docker-compose.yaml up auth
docker_run_inventory:
	docker compose -f docker-compose.yaml up inventory
docker_run_sales:
	docker compose -f docker-compose.yaml up sales
docker_run_finance:
	docker compose -f docker-compose.yaml up finance
docker_run_frontend:
	docker compose -f docker-compose.yaml up frontend

docker_run_apps:
	docker compose -f docker-compose.yaml --profile app up

docker_run_dbs:
	docker compose -f docker-compose.yaml --profile database up

docker_run_all:
	docker compose -f docker-compose.yaml --profile all up

docker_down_apps:
	docker compose -f docker-compose.yaml --profile app down -v

docker_down_dbs:
	docker compose -f docker-compose.yaml --profile database down -v

docker_down_all:
	docker compose -f docker-compose.yaml --profile all down -v