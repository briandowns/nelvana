GO ?= go

OS := $(shell uname -s)

MAKE = make
ifeq ($(OS), FreeBSD)
    MAKE = gmake
endif

BINDIR  = bin
BINARIES = nelvana-keys nelvana-exec nelvana-server nelvanactl

.PHONY: all
all:
	for binary in $(BINARIES); do \
		$(MAKE) -C cmd/$$binary; \
	done

.PHONY: image
image:
	$(DOCKER) buildx build \
		$(IID_FILE_FLAG) \
		$(BUILDX_ARGS) \
		--platform=$(TARGET_PLATFORMS) \
		--tag $(IMAGE_NAME) \
		--load \
		.

.PHONY: push-image
push-image:
	$(DOCKER) buildx build \
		$(IID_FILE_FLAG) \
		$(BUILDX_ARGS) \
		--platform=$(TARGET_PLATFORMS) \
		--tag $(IMAGE_NAME) \
		--push \
		.

.PHONY: clean
clean:
	rm -f $(BINDIR)/*
