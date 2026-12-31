# BarberFlow API • development Makefile
#
# Targets:
#   make build        Build the api binary
#   make run          Run the api server from source
#   make test         Run unit tests
#   make vet          Run go vet
#   make fmt          Check formatting
#   make lint         Run gofmt + go vet
#   make compose-up   Start local PostgreSQL and Redis
#   make compose-down Stop local services
#   make tidy         Tidy Go modules
#   help              Show this help

GO      ?= go
BINARY  ?= bin/barberflow-api
SRC     := ./cmd/api

.PHONY: all build run test vet fmt lint compose-up compose-down tidy help

all: build

build:
	mkdir -p $(dir $(BINARY))
	$(GO) build -o $(BINARY) $(SRC)

run:
	$(GO) run $(SRC)

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt -l .

lint: fmt vet

compose-up:
	docker compose up -d

compose-down:
	docker compose down

tidy:
	$(GO) mod tidy

help:
	@echo "BarberFlow API development targets:"
	@echo "  build        Build the api binary"
	@echo "  run          Run the api server from source"
	@echo "  test         Run unit tests"
	@echo "  vet          Run go vet"
	@echo "  fmt          Check formatting"
	@echo "  lint         Run gofmt + go vet"
	@echo "  compose-up   Start local PostgreSQL and Redis"
	@echo "  compose-down Stop local services"
	@echo "  tidy         Tidy Go modules"
