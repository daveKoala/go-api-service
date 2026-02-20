.PHONY: help dev run test docs build install-air install-swag

.DEFAULT_GOAL := help
AIR_VERSION ?= latest
AIR_BIN ?= $(or $(shell command -v air 2>/dev/null),$(shell go env GOPATH)/bin/air)
SWAG_VERSION ?= latest
SWAG_BIN ?= $(or $(shell command -v swag 2>/dev/null),$(shell go env GOPATH)/bin/swag)

#/** Show available make targets */
help:
	@awk 'BEGIN {esc=sprintf("%c",27); cyan=esc "[36m"; gray=esc "[90m"; reset=esc "[0m"; print cyan "Available targets:" reset} /^#\/\*\*/ {desc=$$0; sub("^#\/\\*\\* ","",desc); sub(" \\*\/$$","",desc); getline; if ($$0 ~ /^[a-zA-Z0-9_.-]+:/) {target=$$1; sub(":$$","",target); printf "  %s%-12s%s %s%s%s\n", cyan, target, reset, gray, desc, reset}}' $(MAKEFILE_LIST)

#/** Run API with live reload (requires air) */
dev:
	@[ -x "$(AIR_BIN)" ] || { \
		echo "air is not installed. Run: make install-air"; \
		echo "Expected binary at: $(AIR_BIN)"; \
		exit 1; \
	}
	"$(AIR_BIN)" -c .air.toml

#/** Run API once (no live reload) */
run:
	go run ./cmd/api

#/** Run all tests */
test:
	go test ./...

#/** Generate embedded OpenAPI files (internal/apidocs/static/swagger.{json,yaml}) */
docs:
	@[ -x "$(SWAG_BIN)" ] || { \
		echo "swag is not installed. Run: make install-swag"; \
		echo "Expected binary at: $(SWAG_BIN)"; \
		exit 1; \
	}
	"$(SWAG_BIN)" init -g cmd/api/main.go -o internal/apidocs/static --parseInternal --outputTypes json,yaml

#/** Generate docs and build the API binary */
build: docs
	go build -o ./tmp/api ./cmd/api

#/** Install air into GOPATH/bin (override with AIR_VERSION=vX.Y.Z) */
install-air:
	go install github.com/air-verse/air@$(AIR_VERSION)

#/** Install swag into GOPATH/bin (override with SWAG_VERSION=vX.Y.Z) */
install-swag:
	go install github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION)
