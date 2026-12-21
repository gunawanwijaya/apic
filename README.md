# <img src="assets/apic.svg" alt="apic" width="32" height="32" align="absmiddle" /> apic — Zero-Dependency OpenAPI/WSDL & Go SDK Compiler

[![CI](https://github.com/gunawanwijaya/apic/actions/workflows/ci.yml/badge.svg)](https://github.com/gunawanwijaya/apic/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/gunawanwijaya/apic.svg)](https://pkg.go.dev/github.com/gunawanwijaya/apic)
[![Go Version](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`apic` is a pure-Go (`stdlib`-only) compiler that upgrades **Swagger 2.0**, **OpenAPI 3.0 / 3.1 / 3.2**, and **WSDL 1.1 / XSD 1.0** contracts into canonical **OpenAPI 3.2.1** and compiles OpenAPI `3.2.x` into **single-file, zero-dependency Go SDKs**. It also builds to `apic.wasm` (`wasip1`) powering the static browser Inspector.

* **Architecture & invariants:** [`docs/architecture.md`](docs/architecture.md)
* **Inspector workbench & validation:** [`docs/inspector.md`](docs/inspector.md)
* **Budgets, gates, corpus & open items:** [`QUALITY.md`](QUALITY.md)

## Quickstart (Go 1.26+)

> **Why Go 1.26+?** Deterministic `go/format` output across dev/CI plus native `encoding/json` `omitzero`, `iter.Seq2` streaming, method-routed `net/http.ServeMux`, and `http.NewResponseController` with zero backports.

Pin `apic` in `go.mod` (recommended) or install globally:

```bash
go get -tool [github.com/gunawanwijaya/apic/cmd/apic@latest](https://github.com/gunawanwijaya/apic/cmd/apic@latest)
# Optional typed mocks for the generated API interface:
go get -tool go.uber.org/mock/mockgen@latest
# Standalone binary:
go install [github.com/gunawanwijaya/apic/cmd/apic@latest](https://github.com/gunawanwijaya/apic/cmd/apic@latest)
```

Two-stage `//go:generate` workflow:

```go
//go:generate go tool apic convert -to openapi@3.2 -in swagger.yaml -out openapi_gen.json
//go:generate go tool apic generate -in openapi_gen.json -out petstore_gen.go -pkg petstore
//go:generate go tool mockgen -typed -destination=petstore_mock_gen_test.go -package=petstore . API
package petstore
```

Or stream directly over Unix pipes without intermediate files:

```bash
curl -fsSL [https://petstore.swagger.io/v2/swagger.yaml](https://petstore.swagger.io/v2/swagger.yaml) \
  | apic convert -to openapi@3.2 \
  | apic generate -out petstore_gen.go -pkg petstore
```

Use the emitted `*Client` and `*Server`:

```go
cli := petstore.NewClient(&http.Client{Timeout: 10 * time.Second})
cli.BaseURL = "[https://petstore.swagger.io/v2](https://petstore.swagger.io/v2)"

pet, err := cli.GetPetByID(ctx, petstore.GetPetByIDRequest{PetID: 42})

srv := petstore.NewServer(petstore.Handlers{
	GetPetByID: func(ctx context.Context, req petstore.GetPetByIDRequest) (petstore.GetPetByIDResponse, error) {
		return petstore.GetPetByIDResponse{Pet: petstore.Pet{ID: &req.PetID, Name: "achilles", PhotoURLs: []string{}}}, nil
	},
})
```

Generated SDKs include structs/unions/enums, symmetric `API` interface, `http.RoundTripper` auth transports, typed `4xx`/`5xx`/RFC 9457 `ProblemDetails` errors, `iter.Seq2` SSE/NDJSON streaming, `io.Pipe` multipart `InputFile` uploads, and `Webhook` handlers.

## Supported Dialects

| Input Dialect | Versions | Input Format | Handling |
| :--- | :--- | :--- | :--- |
| **Swagger** | `2.0` | JSON, YAML 1.2 | Upgrades `host`/`basePath`/`schemes`, `definitions`, `parameters`, `securityDefinitions`, `consumes`/`produces`, and `in: formData` files to OpenAPI `3.2.1`. |
| **OpenAPI 3.0** | `3.0.0` – `3.0.4` | JSON, YAML 1.2 | Normalizes `nullable`, `exclusiveMinimum`/`Maximum`, and component refs. |
| **OpenAPI 3.1** | `3.1.0` – `3.1.1` | JSON, YAML 1.2 | Hoists `$defs` into `#/components/schemas/`, preserves boolean schemas, `const` discriminators, and type arrays. |
| **OpenAPI 3.2** | `3.2.0` – `3.2.1` | JSON, YAML 1.2 | Native target for `generate`: `QUERY`, `additionalOperations`, `in: "querystring"`, `itemSchema` streaming, `discriminator.defaultMapping`. |
| **WSDL 1.1 / XSD 1.0** | SOAP 1.1/1.2 (`document/literal`), standalone XSD | XML | Auto-detected by leading `<`; emits `x-soap` metadata and `anyOf` for `xs:union`; fails closed on `rpc/encoded`, `xs:redefine`, and WSDL 2.0. |
| **External `$ref` / Imports** | All above | Explicit Resolver | Sans-I/O: routes all external local and remote refs through `-resolver <cmd>` (CLI) or `need`/`resume` (WASM). |

## CLI Reference

```text
apic convert  -to <protocol>@<version> [-in <spec|->] [-out <spec|->] [-resolver <cmd>] [-partial] [-graph <dag.json>]
apic generate [-in <openapi-3.2|->] [-out <apic_gen.go|->] [-pkg sdk] [-components client,server,webhook|none] [-methods list] [-resolver <cmd>]
apic version
```

| Flag | Description |
| :--- | :--- |
| `-to openapi@3.2` | Required `convert` target (`openapi@3.2` or `openapi@3.1`). |
| `-pkg <name>` | Go package name for `generate` (default `sdk`). |
| `-components <list>` | `client`, `server`, `webhook` (default: all three), or `none` for types + `API` interface only. |
| `-methods <list>` | Comma-separated `operationId` allowlist; tree-shakes unreachable schemas and transports. |
| `-resolver <path>` | Executable invoked as `<resolver> <ref>` for external `$ref`/XSD imports (see [`examples/resolver/`](examples/resolver/README.md)). |
| `-partial` / `-graph <path>` | Allow partial conversion and emit the dependency/failure `depgraph` JSON (`ref:` / `schema:` IDs). |

Spec `diff` is exposed via WASM ABI v2 and the Inspector UI (not as a CLI subcommand).

## Repository Map

| Path | Purpose |
| :--- | :--- |
| [`cmd/apic/`](cmd/apic/) | Single entrypoint for native CLI and `wasip1` reactor `apic.wasm` |
| [`internal/`](internal/) | YAML 1.2, OpenAPI, WSDL/XSD, Go backend, WASM ABI v2, and `internal/exert` gate helper |
| [`examples/rest-openapi/`](examples/rest-openapi/) | Offline end-to-end Go SDK module (`make examples`) |
| [`examples/resolver/`](examples/resolver/README.md) | Unified `-resolver` & WASM host resolvers (`sh`, `py`, `go`, `mjs`) |
| [`examples/hew/`](examples/hew/README.md) | Offline Telegram Bot API generator feeding OpenAPI `3.2.1` into `apic` |
| [`examples/wasm-node/`](examples/wasm-node/) | Node.js ABI v2 smoke, `need`/`resume`, `diff`, and fixture benchmark runner (`make wasm-test`) |
| [`web/src/`](web/src/) & [`web/inspector/`](web/inspector/) | Zero-build ESM SDK + Worker bridge and static `lmnop` Inspector |
| [`docs/`](docs/) & [`QUALITY.md`](QUALITY.md) | Living architecture/Inspector manuals and synced quality contract |

## Common Targets & Gates

<!-- README.md -->
Enforced directly from `.exert.jsonl` (`10` gates, `12` tools, `2` edges): `0` direct Go deps, `<= 450` LOC/file, `>= 80%` file / `>= 85%` total `-race` coverage, `<= 6.5 MiB` raw / `<= 1.8 MiB` gzip-9 `apic.wasm`, `<= 288 KiB` Inspector shell, and **6** upstream corpora (`petstore`, `stripe`, `github`, `openai`, `telegram`, `iccp`). See [`QUALITY.md`](QUALITY.md) for the full contract.
<!-- /README.md -->

```bash
make validate      # validate .exert.jsonl graph
make check         # fast inner loop (deps/LOC, WASM purity, vet/lint, Biome/tsc, x06, x07, docs_sync)
make pre-commit    # check + Go -race -shuffle=on tests + web unit tests
make pre-release   # pre-commit + cov + examples + wasm-test + web-size + web-dist + web-cdp + fuzz + corpus
make docs-sync     # rewrite synced <!-- file.md --> blocks from .exert.jsonl
make docs-check    # fail closed if synced doc blocks drifted from .exert.jsonl
make test          # x04.unit_race
make cov           # x04.cov (-race leaderboard against .exert.jsonl budgets)
make fuzz          # x04.fuzz (auto-discovered Fuzz* targets)
make examples      # x04.examples (examples/rest-openapi)
make corpus        # x04.corpus (all 6 upstream corpora; or: seed to pre-fetch)
make build         # build native .cache/exert/bin/apic
make wasm          # build .cache/exert/bin/apic.wasm (wasip1 reactor)
make wasm-size     # x03.wasm_size (raw & gzip-9 budgets from .exert.jsonl)
make wasm-test     # x04.wasm_node (ABI v2 + fixture benchmarks)
make web-build     # alias for web-size
make web-dist      # x03.web_dist (colocated Inspector + apic.wasm into .cache/exert/dist/inspector/)
make web-size      # x03.web_size (shell budget from .exert.jsonl)
make web-cdp       # x04.web_cdp (headless Chromium regression suite)
make web-serve     # build web-dist and serve at [http://127.0.0.1:8080/inspector/](http://127.0.0.1:8080/inspector/)
make bench         # Go benchmarks sorted by ns/op
make stats         # x05.stats (LOC + coverage leaderboards from .exert.jsonl)
make doctor        # verify Go, gofmt, golangci-lint v2, and git
make hooks         # install managed pre-commit hook
make clean         # remove .cache/exert
make purge         # remove .cache (including corpus cache)
```
