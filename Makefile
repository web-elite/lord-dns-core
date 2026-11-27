BINARY := bin/lord-dns
.PHONY: build test fmt vet check
build:
	mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/lord-dns
test:
	go test ./...
fmt:
	gofmt -w cmd internal
vet:
	go vet ./...
check: test vet build
