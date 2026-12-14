.DEFAULT_GOAL := help

APP_NAME := experiment-comparator
IMAGE_TAG ?= local
IMAGE := $(APP_NAME):$(IMAGE_TAG)
CONTAINER := $(APP_NAME)
PORT ?= 8080

.PHONY: help fmt tidy vet build test coverage run \
        docker-build docker-run docker-stop \
        docker-logs docker-status docker-health

help:
	@echo "Experiment Comparator"
	@echo ""
	@echo "Development commands:"
	@echo "  make fmt            Format source code"
	@echo "  make tidy           Update Go dependencies"
	@echo "  make vet            Run static analysis"
	@echo "  make build          Check application compilation"
	@echo "  make test           Run automated tests"
	@echo "  make coverage       Generate coverage report"
	@echo "  make run            Run application locally"
	@echo ""
	@echo "Docker commands:"
	@echo "  make docker-build   Build Docker image"
	@echo "  make docker-run     Start Docker container"
	@echo "  make docker-stop    Stop Docker container"
	@echo "  make docker-logs    View container logs"
	@echo "  make docker-status  View container status"
	@echo "  make docker-health  View container health"

fmt:
	go fmt ./...

tidy:
	go mod tidy

vet:
	go vet ./...

build:
	go build ./...

test:
	go test ./... -v -count=1

coverage:
	go test ./... -count=1 -coverprofile=coverage.out
	go tool cover -func=coverage.out
	go tool cover -html=coverage.out -o coverage.html

run:
	go run ./cmd/server

docker-build:
	docker build -t $(IMAGE) .

docker-run:
	docker run -d --rm \
		--name $(CONTAINER) \
		-p 127.0.0.1:$(PORT):8080 \
		$(IMAGE)

docker-stop:
	docker stop $(CONTAINER)

docker-logs:
	docker logs -f $(CONTAINER)

docker-status:
	docker ps -a --filter "name=$(CONTAINER)"

docker-health:
	docker inspect --format='{{.State.Health.Status}}' $(CONTAINER)