BIN     := bin/knotwork
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build test lint serve docker clean

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/knotwork

test:
	go test -race ./...

lint:
	golangci-lint run ./...

serve: build
	$(BIN) serve

docker:
	docker build --build-arg VERSION=$(VERSION) -t knotwork:$(VERSION) .

clean:
	rm -rf bin dist
