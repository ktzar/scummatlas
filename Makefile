test:
	go test ./...

coverage:
	./coverage.sh

install:
	go install ./cmd/...
