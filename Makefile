BIN_NAME := arcctl
BIN_DIR := bin

build:
	go build -v -o $(BIN_DIR)/$(BIN_NAME) -v ./main.go;
install: build
	mv $(BIN_DIR)/$(BIN_NAME) /usr/local/bin/$(BIN_NAME)
	rm -fr ./bin



