.PHONY: build run test clean

BINARY := http-proxy
PKG := ./...

build:
	go build -o $(BINARY) $(PKG)

run: build
	./$(BINARY)

test:
	go test -race $(PKG)

clean:
	rm -f $(BINARY)
