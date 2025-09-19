BINARY_NAME=my-gin-app

.PHONY: run build test clean

run:
	go run ./cmd/server/main.go

build:
	go build -o ${BINARY_NAME} ./cmd/server/main.go


test:
	go test ./...

clean:
	go clean
	rm -f ${BINARY_NAME}
