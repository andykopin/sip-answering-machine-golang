.PHONY: build test lint clean cover cover-html cover-func

BINARY_NAME=answering-machine
BUILD_DIR=bin
COVER_OUT=coverage.out
COVER_HTML=coverage.html

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/answering-machine

test:
	go test ./...

cover:
	go test -coverprofile=$(COVER_OUT) ./...
	go tool cover -func=$(COVER_OUT)

cover-html:
	go test -coverprofile=$(COVER_OUT) ./...
	go tool cover -html=$(COVER_OUT) -o $(COVER_HTML)
	open $(COVER_HTML)

cover-func:
	go test -coverprofile=$(COVER_OUT) ./...
	go tool cover -func=$(COVER_OUT) | grep -v "100.0%"

lint:
	golangci-lint run

clean:
	rm -rf $(BUILD_DIR) $(COVER_OUT) $(COVER_HTML)

sipp-uac:
	sipp -sn uac 127.0.0.1:5060 -m 1
