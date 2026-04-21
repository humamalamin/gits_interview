.PHONY: run build test docker-up docker-down swagger tidy

run:
	go run cmd/server/main.go

build:
	go build -o bin/server cmd/server/main.go

test:
	go test -v ./...

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

swagger:
	swag init -g cmd/server/main.go --parseDependency --parseInternal

tidy:
	go mod tidy
