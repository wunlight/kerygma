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