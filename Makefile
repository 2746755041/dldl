PYTHON ?= python
GO ?= go
BUF ?= buf

.PHONY: proto gen-routes build test tidy fmt

proto:
	$(BUF) generate

gen-routes:
	$(PYTHON) scripts/gen_mid_routes.py

fmt:
	$(GO) fmt ./...

tidy:
	$(GO) mod tidy

build:
	$(GO) build ./...

test:
	$(GO) test ./...
