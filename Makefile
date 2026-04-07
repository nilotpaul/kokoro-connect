run: build
	@bin/kc

build:
	@go build -o bin/kc .

build-all:
	@GOOS=linux GOARCH=amd64 go build -o bin/kc .
	@GOOS=windows GOARCH=amd64 go build -o bin/kc.exe .
