.PHONY: build test test/cover lint lint/golangci lint/gopls

build:
	go build ./...

test:
	go test -race ./...

test/cover:
	go test -race -covermode=atomic -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

lint: lint/golangci lint/gopls

lint/golangci:
	golangci-lint run --timeout=5m ./...

lint/gopls:
	@go_files="$$(go list -f '{{$$dir := .Dir}}{{range .GoFiles}}{{$$dir}}/{{.}} {{end}}{{range .TestGoFiles}}{{$$dir}}/{{.}} {{end}}{{range .XTestGoFiles}}{{$$dir}}/{{.}} {{end}}' ./...)" || exit $$?; \
	output="$$(gopls check -severity=hint $$go_files 2>&1)"; status=$$?; \
	if [ $$status -ne 0 ] || [ -n "$$output" ]; then printf '%s\n' "$$output"; exit 1; fi
