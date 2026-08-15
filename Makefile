.PHONY: build run test fmt lint proto-gen migrate-diff migrate-apply migrate-status

# Default SQLite target for Atlas; override with DATABASE_URL=...
DATABASE_URL ?= sqlite://$(HOME)/.xbuddy/xbuddy.db?_fk=1
export DATABASE_URL

build:
	go build -o bin/xbuddy ./cmd/xbuddy

run:
	go run ./cmd/xbuddy

test:
	go test ./...

fmt:
	gofmt -w .

lint:
	golangci-lint run || true

proto-gen:
	buf generate --template buf.gen.yaml

migrate-diff:
	atlas migrate diff --env gorm

migrate-apply:
	atlas migrate apply --env gorm

migrate-status:
	atlas migrate status --env gorm
