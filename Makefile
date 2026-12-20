.DEFAULT_GOAL := check
.PHONY: validate check pre-commit pre-release build wasm wasm-size wasm-test web-build web-dist web-size web-cdp web-serve test cov bench fuzz stats examples corpus seed doctor hooks clean purge ensure-exert

SHELL         := /usr/bin/env bash
.SHELLFLAGS   := -eu -o pipefail -c
TOOL          := .cache/exert/bin/tool
APIC_BIN      := .cache/exert/bin/apic
APIC_WASM     := .cache/exert/bin/apic.wasm
TOOL_SRCS     := $(wildcard internal/exert/*.go)
EXERT_VERSION := v0.6.0
EXERT_SHA256  := 3f539d6e777cf8a9b8781efa898094625304601d6df7204581d92276a341cff5
EXERT_LOCAL   := .cache/exert/bin/exert
EXERT         := $(shell command -v exert 2>/dev/null || ([ -x ../exert/target/release/exert ] && echo ../exert/target/release/exert) || echo $(EXERT_LOCAL))
JQ            ?= $(shell command -v jq >/dev/null 2>&1 && echo "jq -c ." || echo "cat")
EXERT_RUN     = @bash -eu -o pipefail -c 'rc=0; "$(EXERT)" "$$@" | $(JQ) || rc=$$?; printf "\n"; exit $$rc' _

EXERT_SHA256_DARWIN_ARM64 := 3cd5a34c2943f6be6b2e20795cbb63e0b2e41f914ca55ff07a90c65bf62e92b3

ensure-exert:
	@if [ ! -x "$(EXERT)" ]; then \
		mkdir -p .cache/exert/bin; \
		os=$$(uname -s); arch=$$(uname -m); \
		case "$$os:$$arch" in \
			Linux:x86_64)  asset="exert-x86_64-unknown-linux-gnu"; sha="$(EXERT_SHA256)" ;; \
			Darwin:arm64)  asset="exert-aarch64-apple-darwin"; sha="$(EXERT_SHA256_DARWIN_ARM64)" ;; \
			*) echo "unsupported platform $$os/$$arch for exert bootstrap (available: Linux/x86_64, Darwin/arm64); install exert on PATH" >&2; exit 1 ;; \
		esac; \
		echo "bootstrapping exert $(EXERT_VERSION) ($$asset)..."; \
		tmp="$(EXERT_LOCAL).tmp"; \
		rm -f "$$tmp"; \
		curl -fsSL "https://github.com/gunawanwijaya/exert/releases/download/$(EXERT_VERSION)/$$asset" -o "$$tmp"; \
		if command -v sha256sum >/dev/null 2>&1; then \
			echo "$$sha  $$tmp" | sha256sum -c - || { rm -f "$$tmp"; exit 1; }; \
		elif command -v shasum >/dev/null 2>&1; then \
			echo "$$sha  $$tmp" | shasum -a 256 -c - || { rm -f "$$tmp"; exit 1; }; \
		else \
			echo "missing sha256sum/shasum for exert checksum verification" >&2; rm -f "$$tmp"; exit 1; \
		fi; \
		chmod +x "$$tmp" && mv "$$tmp" "$(EXERT_LOCAL)"; \
	fi

.cache/exert/bin/tool: $(TOOL_SRCS)
	@mkdir -p .cache/exert/bin
	@go build -o .cache/exert/bin/tool ./internal/exert

validate: ensure-exert
	$(EXERT_RUN) -n

check: ensure-exert
	$(EXERT_RUN) -j 0 -s dev -e fast_verify

pre-commit: ensure-exert
	$(EXERT_RUN) -j 0 -s dev -e pre_commit

pre-release: pre-commit cov examples wasm-test web-size web-cdp corpus

test: ensure-exert
	$(EXERT_RUN) x04.unit_race

cov: ensure-exert
	$(EXERT_RUN) x04.cov

examples: ensure-exert
	$(EXERT_RUN) x04.examples

wasm-size: ensure-exert
	$(EXERT_RUN) x03.wasm_size

wasm-test: ensure-exert
	$(EXERT_RUN) x04.wasm_node

web-build:
	@npm --prefix web run build

web-dist: wasm
	@node web/inspector/build.mjs --out .cache/exert/dist/inspector --with-wasm $(APIC_WASM)

web-size: ensure-exert
	$(EXERT_RUN) x03.web_size

web-cdp: ensure-exert
	$(EXERT_RUN) x04.web_cdp

web-serve: web-build wasm
	@node web/inspector/serve.mjs --port 8080

fuzz: ensure-exert
	$(EXERT_RUN) x04.fuzz

corpus: ensure-exert
	$(EXERT_RUN) x04.corpus

seed: $(TOOL)
	@$(TOOL) corpus -fetch-only all

build:
	@mkdir -p .cache/exert/bin
	@go build -trimpath -o .cache/exert/bin/apic ./cmd/apic

wasm:
	@mkdir -p .cache/exert/bin
	@GOOS=wasip1 GOARCH=wasm go build -trimpath -ldflags="-s -w" -buildmode=c-shared -o .cache/exert/bin/apic.wasm ./cmd/apic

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
