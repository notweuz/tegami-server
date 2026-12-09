.PHONY: build run clean test swag

build:
	go build -o ./bin/tegami-server ./cmd/tegami-server

test:
	go test ./...

run: build
	./bin/tegami-server

clean:
	rm -rf ./bin

swag:
	swag init -d ./cmd/tegami-server,./internal
