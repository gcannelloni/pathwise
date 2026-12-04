.PHONY: check run

# Quality gate: vet, tests, and the 200-line and gofmt checks in quality_test.go.
check:
	go vet ./...
	go test ./...

run:
	go run ./cmd/pathwise
