BINARY_NAME=lem-in
GO=go

.PHONY: all build clean

all: build

build:
	@$(GO) build -o $(BINARY_NAME) ./cmd/lemin

clean:
	@rm -f $(BINARY_NAME)