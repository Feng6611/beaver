export GOCACHE := /private/tmp/muster-gocache
export GOMODCACHE := /private/tmp/muster-gomod
export GOPATH := /private/tmp/muster-gopath

.PHONY: build test vet
build:
	go build -o bin/muster ./cmd/muster
test:
	go test ./...
vet:
	go vet ./...
