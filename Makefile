build:
	go build -o bin/app ./cmd/server

run: build
	./bin/app

clean:
	rm -rf ./bin

clean-all: clean
	go clean
	go mod tidy
	rm app.db
	rm app.log

.PHONY: build run clean