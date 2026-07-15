PREFIX ?= $(HOME)/.local
BINDIR = $(PREFIX)/bin
BUILDDIR = ./build

.PHONY: build
build:
	go build -o $(BUILDDIR)/tbex ./cmd/tbex

.PHONY: test
test: fmt vet
	go test -v ./...

.PHONY: vet
vet:
	go vet ./...

.PHONY: fmt
fmt:
	go fmt ./...

.PHONY: install
install: build
	mkdir -p $(BINDIR)
	install -m 0755 $(BUILDDIR)/tbex $(BINDIR)/tbex

.PHONY: uninstall
uninstall:
	rm -f $(BINDIR)/tbex

.PHONY: clean
clean:
	rm -rf $(BUILDDIR)
