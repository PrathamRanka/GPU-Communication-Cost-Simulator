.PHONY: run test csv
run:
	go run ./cmd/copycost -profile paper
test:
	go test ./...
csv:
	go run ./cmd/copycost -profile paper -csv examples/paper-results.csv
