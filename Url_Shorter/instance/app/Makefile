.PHONY: up down logs api worker frontend test test-backend test-integration test-frontend typecheck build e2e fmt

up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f api worker frontend

api:
	cd backend && go run ./cmd/api

worker:
	cd backend && go run ./cmd/worker

frontend:
	cd frontend && npm run dev

test: test-backend test-frontend

test-backend:
	cd backend && go test ./...

test-integration:
	cd backend && TEST_DATABASE_URL='postgres://shortlink:shortlink@localhost:5432/shortlink?sslmode=disable' TEST_REDIS_ADDR='localhost:6379' go test -tags integration ./...

test-frontend:
	cd frontend && npm test

typecheck:
	cd frontend && npm run typecheck

build:
	cd backend && go build ./...
	cd frontend && npm run build

e2e:
	cd frontend && npm run e2e

fmt:
	cd backend && gofmt -w .
	cd frontend && npm run typecheck
