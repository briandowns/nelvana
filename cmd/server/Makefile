include ../Makefile

GO = go

BINDIR := ../../bin
BINARY := nelvana-server

GIT_SHA           = $(shell git rev-parse HEAD)
VERSION           ?= snapshot-${GIT_SHA}
override LDFLAGS += -X main.gitSHA=$(GIT_SHA) -X main.version=$(VERSION) -X main.name=$(BINARY) -extldflags '-static -Wl,--fatal-warnings'
TAGS              = "netgo osusergo no_stage static_build"

$(BINDIR)/$(BINARY): clean
	$(GO_COMPILE);

.PHONY: clean
clean:
	$(GO) clean
	rm -f $(BINDIR)/$(BINARY)
