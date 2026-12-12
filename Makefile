export GOCACHE := /private/tmp/muster-gocache
export GOMODCACHE := /private/tmp/muster-gomod
export GOPATH := /private/tmp/muster-gopath

VERSION ?= dev

.PHONY: build test vet
build:
	go build -ldflags "-X github.com/Feng6611/beaver/internal/report.Version=$(VERSION)" -o bin/beaver ./cmd/beaver
test:
	go test ./...
vet:
	go vet ./...
