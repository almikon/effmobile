.PHONY: help build run docker-up docker-down test clean swagger

help:
	@echo "Available commands:"
	@echo "  make build       - Build the application"
	@echo "  make run         - Run the application locally"
	@echo "  make docker-up   - Start services with Docker Compose"
	@echo "  make docker-down - Stop Docker Compose services"
	@echo "  make test        - Run tests"
	@echo "  make clean       - Remove build artifacts"
	@echo "  make swagger     - Generate Swagger documentation"

build:
	go build -o subscription-service.exe ./cmd/api

run:
	go run ./cmd/api

docker-up:
	docker-compose up --build

docker-down:
	docker-compose down

test:
	go test -v ./...

clean:
	rm -f subscription-service.exe
	rm -f api.exe

swagger:
	swag init -g cmd/api/main.go

tidy:
	go mod tidy

fmt:
	go fmt ./...

lint:
	golangci-lint run
