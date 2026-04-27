#!/usr/bin/make -f

SHELL :=/bin/sh
.SHELLFLAGS :=-ec

empty :=
space :=$(empty) $(empty)
comma :=,

.NOTPARALLEL:

BIN := sentry-api-proxy

OUTDIR ?= .
OUTSFX ?=
OUTBIN ?= $(OUTDIR)/$(BIN)$(OUTSFX)

export GO ?= go
export CGO_ENABLED ?= 0

## purego:
##   use pure Go (in common)
## math_big_pure_go:
##   use pure Go in math/big
## nethttpomithttp2:
##   omit HTTP/2 support in net/http
## nopgxregisterdefaulttypes:
##   https://pkg.go.dev/github.com/jackc/pgx/v5/pgtype#hdr-Reducing_Compiled_Binary_Size
GO_BUILDTAGS ?=
GO_BUILDTAGS += nethttpomithttp2 nopgxregisterdefaulttypes

GO_BUILDFLAGS ?=
GO_BUILDFLAGS += -trimpath

GO_LDFLAGS ?=
ifeq ($(RELMODE),1)
  GO_LDFLAGS += -s -w
endif

.PHONY: all
all: build

.PHONY: clean build dev-build ci-clean

clean:
	$(if $(wildcard $(OUTBIN)),rm -fv $(OUTBIN),:)

build: $(OUTBIN)

test_git = git -c log.showsignature=false show -s --format=%H:%ct

$(OUTBIN):
	@:; \
	GO_BUILDFLAGS='$(strip $(GO_BUILDFLAGS))' ; \
	if ! $(test_git) >/dev/null 2>&1 ; then \
	    echo "# git information is asbent" >&2 ; \
	    GO_BUILDFLAGS="$${GO_BUILDFLAGS} -buildvcs=false" ; \
	fi ; \
	for i in $$(seq 1 3) ; do \
	    if $(GO) get ; then break ; fi ; \
	done ; \
	$(GO) build -o $@ \
	  $${GO_BUILDFLAGS} \
	  $(if $(strip $(GO_BUILDTAGS)),-tags '$(subst $(space),$(comma),$(strip $(GO_BUILDTAGS)))') \
	  $(if $(strip $(GO_LDFLAGS)),-ldflags '$(strip $(GO_LDFLAGS))') \
	  $(if $(VERBOSE),-v) ; \
	$(GO) version -m $@

dev-build: GO_BUILDFLAGS := -race $(GO_BUILDFLAGS)
# dev-build: GO_BUILDTAGS := $(GO_BUILDTAGS) sentry_api_proxy_debug
dev-build: CGO_ENABLED := 1
dev-build: RELMODE := 0
dev-build: build

ci-clean:
	for d in '$(shell $(GO) env GOCACHE)' '$(shell $(GO) env GOMODCACHE)' ; do \
	    [ -n "$$d" ] || continue ; \
	    [ -d "$$d" ] || continue ; \
	    rm -rf "$$d" ; \
	done
