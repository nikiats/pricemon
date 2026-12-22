-include .env
export CGO_ENABLED=0

.PHONY: run build test generate generate-check migrate-up migrate-down migrate-status fmt tidy

run:
	go run ./cmd/pricemon
build:
	go build -o bin/pricemon ./cmd/pricemon
test:
	go test ./...
generate:
	go tool sqlc generate -f internal/repository/postgres/sqlc.yaml
generate-check: generate
	git diff --exit-code -- internal/repository/postgres/db
migrate-up:
	go tool goose -dir migrations postgres "$(DATABASE_URL)" up
migrate-down:
	go tool goose -dir migrations postgres "$(DATABASE_URL)" down
migrate-status:
	go tool goose -dir migrations postgres "$(DATABASE_URL)" status
fmt:
	go fmt ./...
tidy:
	go mod tidy
