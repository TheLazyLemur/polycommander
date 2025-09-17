.PHONY: build run build-and-run clean

BINARY := build/polycommander
PKG := ./cmd/polycommander/...

run:
	go run $(PKG)

build:
	go build -o $(BINARY) $(PKG)

build-and-run: build
	./$(BINARY)

clean:
	rm -f $(BINARY)

