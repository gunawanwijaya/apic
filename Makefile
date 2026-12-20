.DEFAULT_GOAL := check
.PHONY: validate check pre-commit pre-release build wasm wasm-size wasm-test web-build web-size web-cdp web-serve test cov bench fuzz stats examples corpus seed doctor hooks clean purge ensure-exert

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

ensure-exert:
	@if [ ! -x "$(EXERT)" ]; then \
		mkdir -p .cache/exert/bin; \
		os=$$(uname -s); arch=$$(uname -m); \
		case "$$os:$$arch" in \
			Linux:x86_64)  asset="exert-x86_64-unknown-linux-gnu"; sha="$(EXERT_SHA256)" ;; \
			Linux:aarch64) asset="exert-aarch64-unknown-linux-gnu"; sha="" ;; \
			Darwin:arm64)  asset="exert-aarch64-apple-darwin"; sha="" ;; \
			Darwin:x86_64) asset="exert-x86_64-apple-darwin"; sha="" ;; \
			*) echo "unsupported platform $$os/$$arch for exert bootstrap; install exert on PATH" >&2; exit 1 ;; \
		esac; \
		echo "bootstrapping exert $(EXERT_VERSION) ($$asset)..."; \
		curl -fsSL "https://github.com/gunawanwijaya/exert/releases/download/$(EXERT_VERSION)/$$asset" -o "$(EXERT_LOCAL)"; \
		if [ -n "$$sha" ]; then echo "$$sha  $(EXERT_LOCAL)" | sha256sum -c -; fi; \
		chmod +x "$(EXERT_LOCAL)"; \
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

pre-release: pre-commit cov examples wasm-test corpus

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

web-size: ensure-exert
	$(EXERT_RUN) x03.web_size

web-cdp: ensure-exert
	$(EXERT_RUN) x04.web_cdp

web-serve: web-build wasm
	@ln -sfn ../../bin/apic.wasm .cache/exert/bundle/inspector/apic.wasm
	@echo "Serving apic Inspector at http://127.0.0.1:8080/"
	@node -e 'import("node:http").then(({createServer})=>import("node:fs").then(fs=>import("node:path").then(p=>{const root=p.resolve(".cache/exert/bundle/inspector");const m={".html":"text/html;charset=utf-8",".js":"text/javascript;charset=utf-8",".css":"text/css;charset=utf-8",".wasm":"application/wasm"};createServer((req,res)=>{const rel=(req.url||"/").split("?")[0]==="/"?"index.html":(req.url||"/").split("?")[0].slice(1);const f=p.resolve(root,rel);if(p.relative(root,f).startsWith("..")||!fs.existsSync(f)){res.writeHead(404);res.end();return;}res.writeHead(200,{"Content-Type":m[p.extname(f)]||"application/octet-stream"});fs.createReadStream(f).pipe(res);}).listen(8080,"127.0.0.1");})))'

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
