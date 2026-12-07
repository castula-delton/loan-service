.PHONY: test race bench openapi run

test:
	go test ./...

race:
	go test -race ./...

bench:
	go test -bench=. -benchmem ./...

openapi:
	go run ./tools/genopenapi

run:
	go run ./cmd/server
