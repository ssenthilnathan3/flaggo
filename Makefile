.PHONY: build run test test-race vet fmt-check check

build:
	go build ./cmd/flaggo

run:
	go run ./cmd/flaggo

test:
	go test ./...

test-race:
	go test -race ./...

vet:
	go vet ./...

fmt-check:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)

check: fmt-check test test-race vet
