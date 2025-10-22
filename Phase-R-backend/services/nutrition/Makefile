BUILDPATH := $(CURDIR)
GO := $(shell which go)
GOINSTALL := $(GO) install
GOLIST := $(GO) list
GOVET := $(GO) vet
GOFMT := $(shell which gofmt)
GOLINT := $(shell which golint)
GOLANGCILINT :=$(shell which golangci-lint)
GOSEC := $(shell which gosec)
GOEXCLUDES := -e generated -e swagger -e vendor -e pkg/dep/sources

# Where tools will be installed
export GO111MODULE := on
# export GOBIN := $(BUILDPATH)/bin


.PHONY: all clean build-server authserver vet lint fmt sec golangci-lint install-tools \
	install-golint install-golangci-lint install-gosec

build-server:
	@echo "start building server..."
	@cd $(BUILDPATH)/src/server && $(GO) build -o $(BUILDPATH)/bin/nutrition
	@echo "DONE!!!"

clean:
	@echo "start cleaning..."
	@rm -rf $(BUILDPATH)/bin
	@echo "DONE!!!"

install-golangci-lint:
	@echo "installing golangci-lint ..."
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(shell go env GOPATH)/bin v2.1.5
	@echo "DONE!!!"

install-golint:
	@echo "installing golint (note: deprecated)..."
	@$(GOINSTALL) golang.org/x/lint/golint@latest
	@echo "DONE!!!"

install-gosec:
	@echo "installing gosec ..."
	@cd $(BUILDPATH)/src && $(GOINSTALL) github.com/securego/gosec/v2/cmd/gosec@latest
	@echo "DONE!!!"

install-tools: install-golint install-golangci-lint install-gosec

vet:
	@echo "start vet on server..."
	@cd $(BUILDPATH)/src && $(GOVET) `$(GOLIST) ./... | grep -v $(GOEXCLUDES)`
	@echo "DONE!!!"

lint:
	@echo "start lint on server..."
	@if [ ! -x "$(GOLINT)" ]; then \
		echo "golint not found! Running: make install-golint"; \
		$(MAKE) install-golint; \
	fi
	@cd $(BUILDPATH)/src && $(GOLINT) -set_exit_status `$(GOLIST) ./... | grep -v $(GOEXCLUDES)`
	@echo "DONE!!!"

fmt:
	@echo "start fmt on server..."
	@$(GOFMT) -l $(BUILDPATH)/src | grep -v $(GOEXCLUDES) | xargs -I {} $(GOFMT) -l -w {}
	@echo "DONE!!!"

sec:
	@echo "start gosec on server..."
	@if [ ! -x "$(GOSEC)" ]; then \
		echo "gosec not found! Running: make install-gosec"; \
		$(MAKE) install-gosec; \
	fi
	@cd $(BUILDPATH)/src && $(GOSEC) -quiet ./...
	@echo "DONE!!!"

golangci-lint:
	@echo "start golangci-lint on server..."
	@if [ ! -x "$(GOLANGCILINT)" ]; then \
		echo "golangci-lint not found! Running: make install-golangci-lint"; \
		$(MAKE) install-golangci-lint; \
	fi
	@cd $(BUILDPATH)/src && $(GOLANGCILINT) --timeout 300s run
	@echo "DONE!!!"

nutritionserver: build-server

all: clean vet lint fmt golangci-lint sec nutritionserver
