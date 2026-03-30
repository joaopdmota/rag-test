.PHONY: agents up down migrate build run

agents:
	@bash -c "$$(curl -fsSL https://raw.githubusercontent.com/joaopdmota/antigravity-setup/main/scripts/sync-agents.sh)"

up:
	docker compose up -d --build


down:
	docker compose down

migrate:
	docker compose exec -T db psql -U postgres -d rag_db < migrations/01_init_pgvector.sql

server-logs:
	docker compose logs -f app

ollama-pull:
	docker exec -it rag-test-ollama-1 ollama pull llama3
	docker exec -it rag-test-ollama-1 ollama pull nomic-embed-text
	docker exec -it rag-test-ollama-1 ollama pull phi3

index-cli:
	docker compose exec -it app ./index-cli

ask-cli:
	docker compose exec -it app ./ask-cli

build:
	go build -o tmp/api cmd/api/main.go

run:
	go run cmd/api/main.go