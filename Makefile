-include .env
export

.PHONY: run build test tidy clean

run:
	go run cmd/api/main.go

build:
	go build -o bin/kerygma main.go

test:
	go test ./...

tidy:
	go mod tidy

clean:
	rm -rf bin/

migrate-up:
	goose up

migrate-down:
	goose down

migrate-status:
	goose status

migrate-new:
	@test -n "$(name)" || (echo "usage: make migrate-new name=<nama>" && exit 1)
	goose -s create $(name) sql
