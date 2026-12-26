TARGET := gateway
CGO_ENABLED := 0
GOGC := 100
GOOS := darwin
GOARCH := amd64
CMD_API_DIR := cmd/gateway
BIN_DIR := bin

GO_ENV_VAR := GOGC=$(GOGC) CGO_ENABLED=$(CGO_ENABLED) GOOS=$(GOOS) GOARCH=$(GOARCH)
FLAGS := -ldflags="-s -w"

all: $(TARGET)
.PHONY: all

build: $(TARGET)
.PHONY: build

$(TARGET):
	$(GO_ENV_VAR) go build $(FLAGS) -o $(BIN_DIR)/$(TARGET) $(CMD_API_DIR)/main.go
.PHONY: $(TARGET)

launch: clean all
	./$(BIN_DIR)/$(TARGET)
.PHONY: launch

run:
	go run $(CMD_API_DIR)/main.go
.PHONY: run

unit-test:
	go test -cover -race -count=1 -v ./internal/... -coverprofile=coverage.out
	go tool cover -func=coverage.out
.PHONY: unit-test

integration-test:
	go test -tags=integration -race -count=1 -v ./tests/integration/...
.PHONY: integration-test

test-html:
	go tool cover -html=coverage.out
.PHONY: test-html

mocks:
	go generate ./...
.PHONY: mocks

migrate:
	@if [ -z "$(name)" ]; then echo "usage: make migrate name=<migration_name>"; exit 1; fi
	migrate create -ext sql -dir migrations -seq $(name)
.PHONY: migrate

swag-init:
	go tool swag init -d ./cmd/gateway,./internal -g main.go -o docs/api --parseInternal
.PHONY: swag-init


lint:
	golangci-lint run ./...
.PHONY: lint

certs:
	openssl req -x509 -newkey rsa:2048 \
		-keyout certs/key.pem \
		-out certs/cert.pem \
		-days 365 \
		-nodes \
		-subj "/C=RU/ST=Moscow/L=Moscow/O=Lumina/CN=localhost"
.PHONY: certs

up:
	docker compose up -d --build
.PHONY: up

down:
	docker compose down
.PHONY: down

clean:
	-rm $(BIN_DIR)/*
.PHONY: clean
