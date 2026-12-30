GOPATH=$(shell go env GOPATH)

# TODO(vtopc): bump to v2:
GOLANGCI_LINT_VERSION=1.43.0
GOLANGCI_LINT_VERSION_TAG=v$(GOLANGCI_LINT_VERSION)
GOLANGCI_LINT_PATH=./bin
GOLANGCI_LINT_INSTALL=curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(GOLANGCI_LINT_PATH) $(GOLANGCI_LINT_VERSION_TAG)
GOLANGCI_LINT=$(GOLANGCI_LINT_PATH)/golangci-lint

.PHONY: test
test:
	go test `go list ./... | grep -v '/mocks'` -cover -count=1 -coverprofile=coverage.txt -covermode=count

.PHONY: deps
deps:
	go mod tidy
	go mod download

# linter:
.PHONY: lint
lint:
	@command -v $(GOLANGCI_LINT) >/dev/null 2>&1 || $(GOLANGCI_LINT_INSTALL)
	@installed_version=$$($(GOLANGCI_LINT) version | sed -n 's/.*version \([0-9][0-9.]*\).*/\1/p'); \
	if [ "$$installed_version" != "$(GOLANGCI_LINT_VERSION)" ]; then \
		$(GOLANGCI_LINT_INSTALL); \
	fi
	$(GOLANGCI_LINT) run
