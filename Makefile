.PHONY: run build test tidy docker-up docker-down docker-logs

run:
	cd backend && go run ./cmd/api

build:
	cd backend && CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/server ./cmd/api

test:
	cd backend && go test ./... -v -race -cover

tidy:
	cd backend && go mod tidy

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

docker-down-volumes:
	docker compose down -v

docker-logs:
	docker compose logs -f api
