.PHONY: run test tidy fmt

tidy:
	go mod tidy

fmt:
	gofmt -w .

test:
	go test ./... -v

run:
	go run ./cmd/api
