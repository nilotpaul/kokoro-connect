run: build
	@bin/kokoroconnect

build:
	@go run . -o bin/kokoroconnect
