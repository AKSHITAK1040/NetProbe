.PHONY: test build fmt

test:
	go test ./...

build:
	go build ./...

fmt:
	go fmt ./...
