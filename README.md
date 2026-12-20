# apic — Zero-Dependency OpenAPI & Go SDK Compiler

[![CI](https://github.com/gunawanwijaya/apic/actions/workflows/ci.yml/badge.svg)](https://github.com/gunawanwijaya/apic/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/gunawanwijaya/apic.svg)](https://pkg.go.dev/github.com/gunawanwijaya/apic)
[![Go Version](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`apic` is a 100% pure-Go (`stdlib`-only) compiler that upgrades **Swagger 2.0** and **OpenAPI 3.0 / 3.1 / 3.2** specifications (JSON or YAML 1.2) into canonical **OpenAPI 3.2.1** documents and compiles them into **single-file, zero-dependency Go SDKs**.

Most OpenAPI generators drag dozens of transitive packages into your `go.mod`, choke on real-world vendor YAML quirks, or dump hundreds of loosely-typed files into your repo. `apic` ships **zero external dependencies** in its own binary *and* in every SDK it generates—implementing YAML 1.2 Core Schema parsing, workspace-contained multi-file `$ref` bundling, `x-www-form-urlencoded` encoding, `iter.Seq2` SSE/NDJSON streaming, and `io.Pipe` multipart uploads purely on Go's standard library.

---

## Why `apic`

* **One File In, One File Out, Zero `go.mod` Pollution:** Emits a single `gofmt`-formatted `*_gen.go` file with idiomatic Go initialisms, embedded `$ref` request/response structs, a symmetric `API` interface, `*Client`, `http.RoundTripper` auth transports (`http` Bearer/Basic, `apiKey`, `oauth2`, `openIdConnect` with dynamic credential hooks), typed `4xx`/`5xx`/RFC 9457 `ProblemDetails` errors, and a concurrency-safe `*Server` + `Webhook` `http.Handler`.
* **Clean Two-Stage Compiler (`convert` -> `generate`):** Normalize messy Swagger `2.0` or OpenAPI `3.0`/`3.1` YAML shards once via `apic convert -to openapi@3.2`, then compile strict OpenAPI `3.2.x` into Go via `apic generate`—either committed for clean PR diffs or piped in memory via `stdin`/`stdout`.
* **Strictly Sans-I/O for Composite Schemas:** `apic` never reads implicit directories, touches credentials, or imports `net/http` during compilation. Any external `$ref` (local or remote) requires an explicit `-resolver <cmd>` (or WASM `need`/`resume` host resolver); see [`examples/resolver/`](examples/resolver/README.md) (`sh`, `py`, `go`, `mjs`).
* **Tree-Shaking & Layer Selection:** Compiling a massive vendor spec like GitHub or Stripe for three endpoints? Pass `-methods getPetById,uploadFile` to prune unreachable schemas and `-components client` (or `none` for types/interface only) to emit strictly what your binary needs.

---

## End-to-End Quickstart (Swagger Petstore 2.0 -> Go SDK)

> **Toolchain Requirement — Go `1.26+` Required:**
> `apic` and the code it generates target **Go 1.26+** (matching Go's active supported release window alongside Go 1.27):
> - **Byte-identical `gofmt` across dev & CI:** `apic` formats generated code in-memory via `go/format` (`go/printer`), whose formatting heuristics evolve across Go releases. Enforcing Go `1.26+` with `go.mod` `tool` pinning ensures deterministic, zero-diff `*_gen.go` output across every developer machine and CI check.
> - **Modern `stdlib` without legacy shims:** Generated SDKs rely directly on `encoding/json` `omitzero` tags, `iter.Seq2` streaming iterators, method-routed `net/http.ServeMux` patterns (`"GET /pet/{petId}"`), and `http.NewResponseController` with zero backport dependencies.

### 1. Install or Pin `apic`

**For project repositories (recommended):** Pin `apic` inside your module's `go.mod` `tool` stanza so every developer and CI runner executes the exact same compiler version via `go tool apic` without global `$PATH` drift:

```bash
go get -tool github.com/gunawanwijaya/apic/cmd/apic@latest
# Optional: pin uber-go/mock if you generate typed mocks for the emitted API interface
go get -tool go.uber.org/mock/mockgen@latest
```

**For standalone shell / Unix pipe usage:** Install the `apic` binary directly into `$GOBIN`:

```bash
go install github.com/gunawanwijaya/apic/cmd/apic@latest
```

### 2. Reproducible `//go:generate` Workflow (Recommended for Teams)

`go generate` does not execute shell pipes (`|`), so `apic` splits normalization and code generation into two explicit, cache-friendly directives:

1. **`apic convert -to openapi@3.2`** reads your upstream Swagger `2.0` / OpenAPI `3.0`–`3.2` `.yaml` or `.json` spec, resolves local `$ref` files, hoists `$defs`, and writes a canonical OpenAPI `3.2.1` spec (`openapi_gen.json`).
2. **`apic generate`** compiles that OpenAPI `3.2.1` spec into a single-file Go package (`petstore_gen.go`). Use `-methods` to tree-shake unused endpoints or `-components client,server,webhook` to select runtime layers.

Download the official Swagger 2.0 Petstore YAML once:

```bash
curl -fsSL https://petstore.swagger.io/v2/swagger.yaml -o swagger.yaml
```

Add `gen.go` to your package:

```go
//go:generate go tool apic convert -to openapi@3.2 -in swagger.yaml -out openapi_gen.json
//go:generate go tool apic generate -in openapi_gen.json -out petstore_gen.go -pkg petstore
//go:generate go tool mockgen -typed -destination=petstore_mock_gen_test.go -package=petstore . API
package petstore
```

Run `go generate ./...` to produce `openapi_gen.json`, `petstore_gen.go`, and typed mocks.

### 3. Alternative: One-Liner Unix Pipe (Zero Intermediate Files)

When prototyping, scripting, or pulling specs in CI without checking intermediate JSON into git, `apic convert` and `apic generate` stream YAML/JSON over `stdin` and `stdout`:

```bash
curl -fsSL https://petstore.swagger.io/v2/swagger.yaml \
  | apic convert -to openapi@3.2 \
  | apic generate -out petstore_gen.go -pkg petstore
```

### 4. Use the Generated `petstore` Client & Server

Every operation compiles to `<Method>(ctx, <Method>Request) (<Method>Response, error)` on both the `API` interface and `*Client`, using standard `*http.Client` transports and streaming `InputFile` readers for `multipart/form-data`:

```go
package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"time"

	"example.com/myapp/petstore"
)

func run(ctx context.Context) error {
	cli := petstore.NewClient(&http.Client{Timeout: 10 * time.Second})
	cli.BaseURL = "https://petstore.swagger.io/v2"

	// 1. Typed query slices (GET /pet/findByStatus?status=available)
	avail, err := cli.FindPetsByStatus(ctx, petstore.FindPetsByStatusRequest{
		Status: []string{"available"},
	})
	if err != nil {
		return err
	}
	fmt.Printf("found %d available pets\n", len(avail.Result))

	// 2. Path params + embedded response struct (GET /pet/{petId})
	pet, err := cli.GetPetByID(ctx, petstore.GetPetByIDRequest{PetID: 42})
	if err != nil {
		return err
	}
	fmt.Println("pet name:", pet.Name)

	// 3. Zero-reflect streaming multipart upload (POST /pet/{petId}/uploadImage)
	img := bytes.NewReader([]byte("...jpeg-bytes..."))
	_, err = cli.UploadFile(ctx, petstore.UploadFileRequest{
		PetID: 42,
		File:  &petstore.InputFile{Filename: "bark.jpg", Reader: img},
	})
	return err
}
```

Need an in-process test double or production HTTP router? `NewServer` wires every route from a `Handlers` struct onto `net/http.ServeMux` with zero `sync/atomic` overhead and automatic `501 Not Implemented` fallbacks for unwired endpoints:

```go
srv := petstore.NewServer(petstore.Handlers{
	GetPetByID: func(ctx context.Context, req petstore.GetPetByIDRequest) (petstore.GetPetByIDResponse, error) {
		return petstore.GetPetByIDResponse{
			Pet: petstore.Pet{ID: &req.PetID, Name: "achilles", PhotoURLs: []string{}},
		}, nil
	},
})

http.ListenAndServe(":8080", srv)
```

---

## OpenAPI Compatibility & Verified Real-World Corpus

### Supported Specification Dialects

| Input Dialect | Versions | Format | How `apic` Handles It |
| :--- | :--- | :--- | :--- |
| **Swagger** | `2.0` | JSON, YAML 1.2 | `apic convert -to openapi@3.2` upgrades `host`/`basePath`/`schemes`, `definitions`, `parameters`, `securityDefinitions`, `consumes`/`produces`, and `in: formData` (`type: file`) into OpenAPI `3.2.1`. |
| **OpenAPI 3.0** | `3.0.0` – `3.0.4` | JSON, YAML 1.2 | Upgrades `nullable: true` to type unions/nullable schemas, normalizes `exclusiveMinimum`/`Maximum`, bundles local `$ref` shards, and lifts component `parameters`, `requestBodies`, `responses`, and `headers`. |
| **OpenAPI 3.1** | `3.1.0` – `3.1.1` | JSON, YAML 1.2 | Hoists JSON Schema 2020-12 `$defs` into `#/components/schemas/`, preserves boolean schemas (`true`/`false`), handles `const` discriminators, and normalizes multi-type arrays (`["string", "null"]`). |
| **OpenAPI 3.2** | `3.2.0` – `3.2.1` | JSON, YAML 1.2 | Native target for `apic generate`: supports HTTP `QUERY`, `additionalOperations`, `in: "querystring"`, SSE/NDJSON/JSON-Seq `itemSchema` streaming (`iter.Seq2`), and `discriminator.defaultMapping`. |
| **WSDL 1.1 / XSD 1.0** | SOAP 1.1 / 1.2 (`document/literal`), standalone XSD | OpenAPI 3.2.1 | Auto-detected by leading `<`; compiles XSD types/facets/attributes/unions/choices + `x-soap` metadata; fails closed on `rpc/encoded`, `xs:redefine`, and WSDL 2.0. |
| **External `$ref`s / Imports** | All above | Unified Resolver | All external local and remote `$ref`/imports delegate to `-resolver <cmd>` (CLI) or `need`/`resume` (WASM); implicit directory/network access is forbidden. |

### Battle-Tested Real-World API Corpus (`make corpus`)

Every release runs `make corpus` (`internal/exert`), which fetches, converts, generates, `go vet`s, and `go build`s complete Go SDKs against five production specifications:

| Upstream API | Source Dialect | Spec Size | Real-World Edge Cases Verified |
| :--- | :--- | :--- | :--- |
| **Swagger Petstore** | Swagger `2.0` YAML | ~28 KB | Legacy `definitions`, CSV/multi query slices, inline `type: file` multipart `InputFile`, `apiKey` + OAuth2 schemes |
| **Stripe API** | OpenAPI `3.0.x` YAML | ~9.4 MB | Dotted schema identifiers (`apps.install`), deep `x-www-form-urlencoded` objects, polymorphic `*Or*` `anyOf` expansions |
| **GitHub v3 REST API** | OpenAPI `3.1.x` YAML | ~16.1 MB | Hyphenated schema/enum names (`security-advisory-ecosystems`), YAML plain-scalar `- ` continuations, `ETag`/header bindings |
| **OpenAI API** | OpenAPI `3.1.x` YAML | ~1.6 MB | SSE streaming (`iter.Seq2`), `int64`-overflowing numeric bounds, overlapping `oneOf`/`anyOf` unions over defined string enums |
| **Telegram Bot API** | OpenAPI `3.2.1` JSON (`hew`) | ~400 KB | 426 schemas & 194 methods, envelope unwrapping, `attach://` nested multipart hoisting, `-components none` contract split |

Run one or all corpora locally (cached under `.cache/corpus/`):

```bash
go run ./internal/exert corpus petstore           # or: stripe | github | openai | telegram | all
go run ./internal/exert corpus -refresh all       # bypass cache and re-fetch latest upstream specs
```

---

## CLI Reference

```text
apic convert  -to <protocol>@<version> [-in <spec.json|yaml|->] [-out <spec.json|yaml|->] [-resolver ./examples/resolver/resolve.sh] [-partial] [-graph <dag.json>]
apic generate [-in <openapi-3.2.json|yaml|->] [-out <apic_gen.go|->] [-pkg sdk] [-components client,server,webhook|none] [-methods list] [-resolver ./examples/resolver/resolve.sh]
apic version
```

| Command / Flag | Description |
| :--- | :--- |
| `convert -to openapi@3.2` | Required target protocol & version (`openapi@3.2` or `openapi@3.1`). Infers JSON vs. YAML output from `-out` extension (or input format when writing to `stdout`). |
| `generate -pkg <name>` | Go package name for emitted code (default `sdk`). Strictly requires an OpenAPI `3.2.x` input document. |
| `-components <list>` | Comma-separated runtime layers to emit: `client`, `server`, `webhook` (default: all three), or `none` for pure types + `API` interface. |
| `-methods <list>` | Comma-separated `operationId` allowlist; tree-shakes all unreachable component schemas, unions, and auth transports. |
| `-resolver <path>` | Executable invoked as `<resolver> <ref>` to resolve all external local and remote `$ref`s (see [`examples/resolver/`](examples/resolver/README.md) for `sh`, `py`, `go`, `mjs` templates). |
| `-partial` | Allow partial compilation when external refs are unresolved instead of failing closed (strict by default). |
| `-graph <path>` | Write the failure/dependency `depgraph` JSON report (`ref:` / `schema:` IDs) to `<path>`. |

---

## Repository Examples & Quality Gates

| Path | Purpose |
| :--- | :--- |
| [`examples/rest-openapi`](examples/rest-openapi) | Self-contained offline Go module (`make examples`) testing `apic convert` -> `apic generate`, Bearer auth, `iter.Seq2` SSE streaming, RFC 9457 errors, webhooks & `mockgen` under `-race` |
| [`examples/resolver/`](examples/resolver/README.md) | Polyglot unified `-resolver` & WASM host resolvers (`sh`, `py`, `go`, `mjs`) |
| [`examples/hew/`](examples/hew/README.md) | External Telegram Bot API scraper piping OpenAPI `3.2.1` into `apic` over stdin/stdout |
| [`web/src/`](web/src/) | Zero-build, zero-dependency ESM SDK, browser resolvers, and `callId`-keyed Worker bridge for `apic.wasm` |
| [`web/inspector/`](web/inspector/) | Static 3-column hairline-sash Inspector built with `lmnop` + `esbuild` (`<= 256 KiB` shell budget; `apic.wasm` streamed separately) |

Every commit is gated by `exert` (`<= 450` LOC per file, `0` external dependencies in `go.mod`, `>= 80%` statement coverage on every file / `>= 85%` overall, `golangci-lint` v2, Biome + strict `tsc`, headless Chromium CDP, and CodeQL):

```bash
make pre-commit    # deps/LOC, WASM purity, race unit tests, web unit tests, vet/lint, Biome/tsc, pinned actions
make test          # go test -race -count=1 ./...
make cov           # per-file race coverage leaderboard (>=80% per file, >=85% total)
make examples      # go generate + go vet + go test -race on examples/rest-openapi
make wasm-size     # build apic.wasm reactor and enforce size budget
make wasm-test     # run Node apic.wasm parity & strict/partial tests
make web-build     # bundle web/inspector/ into .cache/exert/bundle/inspector/
make web-size      # enforce <= 256 KiB Inspector shell bundle budget
make web-cdp       # fail-closed headless Chromium CDP behavioral suite
make web-serve     # serve Inspector + apic.wasm at [http://127.0.0.1:8080/](http://127.0.0.1:8080/) (no-store)
make corpus        # convert + generate + go vet + go build across all 5 real-world APIs
make fuzz          # fuzz YAML parser, OpenAPI upgrader/differ, and Go SDK emitter
make pre-release   # full release gate (pre-commit + cov + examples + wasm-test + corpus)
```
