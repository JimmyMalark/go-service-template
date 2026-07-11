APP_NAME=go-service-template

.PHONY: build run clean test fmt lint docker-build docker-run docker-up docker-down

build:
	go build -o bin/$(APP_NAME) main.go

run:
	go run main.go serve

test:
	go test ./...

fmt:
	go fmt ./...

clean:
	rm -rf bin

docker-build:
	docker build -f deployments/Dockerfile -t $(APP_NAME) .

docker-run:
	docker run --rm -p 8080:8080 $(APP_NAME)

docker-up:
	docker compose -f deployments/docker-compose.yml up --build

docker-down:
	docker compose -f deployments/docker-compose.yml down