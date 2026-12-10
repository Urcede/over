.PHONY: up down build logs test restart ps rebuild-go

up:
	docker compose up -d --build --wait --wait-timeout 180

down:
	docker compose down

build:
	docker compose build

logs:
	docker compose logs -f

test:
	cd backend-go && go test -v ./...

restart:
	docker compose restart

ps:
	docker compose ps

rebuild-go:
	docker compose up -d --build backend-go
