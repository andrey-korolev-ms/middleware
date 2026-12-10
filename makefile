.PHONY: run build test

run:
	go run main.go

build:
	go buils -o myapp main.go

test:
	go test ./...
