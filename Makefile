APP      := meeting-room
BIN      := bin/$(APP)
GO       ?= go

.PHONY: build run test cover lint clean

build:
	$(GO) build -o $(BIN) ./cmd/server

run:
	$(GO) run ./cmd/server

test:
	$(GO) test ./...

cover:
	$(GO) test -race -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out | tail -1

lint:
	golangci-lint run

clean:
	rm -rf bin coverage.out $(APP).db
