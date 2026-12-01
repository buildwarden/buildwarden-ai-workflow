# The loop's own build. wf is always built from this checkout's HEAD: there is
# no binary distribution and no pin (DESIGN.md, "How a session starts").

GOLANGCI_LINT ?= golangci-lint

.PHONY: build test lint

# dist/wf is what the skills, the native wrapper and the installers run.
build:
	go build -o dist/wf ./cmd/wf

# Includes budget/, which fails when a size budget is exceeded.
test:
	go test ./...

lint:
	go vet ./...
	$(GOLANGCI_LINT) run ./...
