BINARY := namescout
VERSION ?= dev
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build check fmt-check test vet release

build:
	mkdir -p bin
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY) .

fmt-check:
	@files="$$(gofmt -l $$(find . -type f -name '*.go'))"; \
		test -z "$$files" || (echo "$$files" && exit 1)

test:
	go test -race ./...

vet:
	go vet ./...

check: fmt-check vet test build

release:
	@test "$(VERSION)" != "dev" || (echo "VERSION is required, for example: make release VERSION=0.3.0" >&2; exit 2)
	./scripts/build-release.sh "$(VERSION)" dist
