.DEFAULT_GOAL := check
.PHONY: validate check pre-commit pre-release build test cov bench fuzz stats examples corpus doctor hooks clean purge

SHELL       := /usr/bin/env bash
.SHELLFLAGS := -eu -o pipefail -c
TOOL        := .cache/exert/bin/tool
APIC_BIN    := .cache/exert/bin/apic
TOOL_SRCS   := $(wildcard internal/exert/*.go)
EXERT       := $(shell command -v exert 2>/dev/null || ([ -x ../exert/target/release/exert ] && echo ../exert/target/release/exert) || echo .cache/exert/bin/exert)

.cache/exert/bin/tool: $(TOOL_SRCS)
	@mkdir -p .cache/exert/bin
	@go build -o .cache/exert/bin/tool ./internal/exert

validate:
	@$(EXERT) -n

check:
	@$(EXERT) -j 0 -s dev -e fast_verify

pre-commit:
	@$(EXERT) -j 0 -s dev -e pre_commit

pre-release: pre-commit cov examples corpus

test:
	@$(EXERT) x04.unit_race

cov:
	@$(EXERT) x04.cov

examples:
	@$(EXERT) x04.examples

fuzz:
	@$(EXERT) x04.fuzz

corpus:
	@$(EXERT) x04.corpus

build:
	@mkdir -p .cache/exert/bin
	@go build -trimpath -o .cache/exert/bin/apic ./cmd/apic

doctor: $(TOOL)
	@$(TOOL) doctor

hooks: $(TOOL)
	@$(TOOL) hooks -install

bench: $(TOOL)
	@$(TOOL) bench -sort=ns

stats: $(TOOL)
	@$(TOOL) all -pkgs="./cmd/apic/... ./internal/..." -warn-loc=450 -warn-cover=80

clean:
	@rm -rf .cache/exert

purge:
	@rm -rf .cache
