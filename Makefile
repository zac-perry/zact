.DEFAULT_GOAL := build
fmt: 
	@go fmt ./...

lint: fmt
	@golint ./...

vet: fmt
	@go vet ./...

build: vet
	@go build -o bin/main .

clean:
	@go clean
	rm bin/main

.PHONY: fmt lint vet build clean
