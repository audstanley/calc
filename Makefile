all: build

build:
	go build -o calc

install:
	go install .

clean:
	rm -f calc

test:
	go test -v ./...

.PHONY: all build install clean test
