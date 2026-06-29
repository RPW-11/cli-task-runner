BINARY := taskrun

test:
	go test ./...

lint:
	go vet ./...

build: lint test
	go build -o $(BINARY) .

run: build
	./$(BINARY) example.yaml

clean:
	rm -f $(BINARY)

.PHONY: build run test lint clean
