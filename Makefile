BINARY_DIR=./bin
BINARY_NAME=barqrista
BARQRISTA_MAIN=./cmd/barqrista/main.go

.PHONY: clean-build
clean-build:
	@echo "Cleaning bin directory"
	if [ -d $(BINARY_DIR) ]; then rm -rf $(BINARY_DIR); fi

.PHONY: build-local
build-local: clean-build
	@echo "Building binary for current environment"
	go build -o ${BINARY_DIR}/${BINARY_NAME} ${BARQRISTA_MAIN}

.PHONE: update-deps
update-deps:
	@echo "Updating dependencies"
	go get -u ./...
	go mod tidy

.PHONY: test
test:
	@echo "Executing go test -short"
	go test -v -short  ./...
