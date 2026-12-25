.PHONY: check generate test race vet example verify-java verify-docs

check: vet test example
	python3 cmd/sdkgen/main.py --check

generate:
	go generate ./...

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

example:
	go run ./examples/quickstart

verify-java:
	python3 cmd/sdkgen/verify_java.py "$(JAR)"

verify-docs:
	python3 cmd/sdkgen/verify_docs.py
