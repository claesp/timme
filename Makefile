FREEBSD_GOARCH ?= amd64

.PHONY: build build-freebsd test integration lint fmt
build:
	go build -o bin/timme ./cmd/timme
build-freebsd:
	CGO_ENABLED=0 GOOS=freebsd GOARCH=$(FREEBSD_GOARCH) go build -o bin/timme-freebsd-$(FREEBSD_GOARCH) ./cmd/timme
test:
	go test -race -timeout=60s ./...
integration:
	go test -race -tags=integration -timeout=60s ./...
lint:
	go vet -tags=integration ./...
	golangci-lint run --build-tags=integration ./...
fmt:
	gofmt -w cmd internal
