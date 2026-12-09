build:
	CGO_ENABLED=0 go install ./...

.PHONY: test

test:
	CGO_ENABLED=0 go test ./... -count 1
