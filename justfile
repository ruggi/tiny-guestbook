# justfile
check:
    test -z "$(gofmt -l .)"
    go vet ./...
    go test ./...

dev:
    go run .
