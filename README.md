awk '{ sub(/^```/, sprintf("%c%c%c", 96, 96, 96)); print }' <<'EOF' > README.md
# apic — Zero-Dependency API Spec & Go SDK Compiler

[![CI](https://github.com/gunawanwijaya/apic/actions/workflows/ci.yml/badge.svg)](https://github.com/gunawanwijaya/apic/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/gunawanwijaya/apic.svg)](https://pkg.go.dev/github.com/gunawanwijaya/apic)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`apic` is a pure-Go (`stdlib`-only) compiler that parses OpenAPI 3.1.0 contracts—and sharded upstream vendor documentation—into **single-file, zero-dependency Go SDKs** (schemas + symmetric `API` contract, `Client`, `securitySchemes` transports + `Server.Auth`, `iter.Seq2` streaming, and concurrency-safe `Server` + `Webhook`) designed for `//go:generate`.

No upstream vendor specs or generated SDK blobs are tracked in the root module—`apic` ships strictly as a deterministic compiler toolchain, combining `protoc`'s IR boundary with `mockgen`'s single-file `go:generate` workflow.

---

## Why `apic` Exists

Generic OpenAPI code generators (`oapi-codegen`, `ogen`) pull heavy dependency trees or choke on polymorphic RPC specs. `apic` handles **modern OpenAPI 3.1 REST**, **SSE/NDJSON streaming**, and **gnarly RPC APIs** (such as the ~600-shard **Telegram Bot API**) in pure `stdlib`:

1. **Sharded Upstream Docs to Locked OpenAPI 3.1.0 (`apic spec`) + Semantic Diff (`apic diff`):** Crawls sharded Markdown graphs concurrently over HTTP/2 with exponential backoff on transient `429`/`5xx` errors, locking a validated `openapi.json` stamped with `x-apic-source-sha256`. `apic diff -fail-on-breaking` gates breaking contract changes in CI.
2. **Symmetric REST + RPC `API` Contract (`mockgen`-Ready):** Compiles `GET`, `POST`, `PUT`, `PATCH`, and `DELETE` operations—binding typed `path`, `query`, and `header` parameters (including `$ref` enums and slices) alongside request bodies onto `<Op>Request` and `<Op>Response` (`200`/`201`/`204`) structs on a single `API` interface.
3. **Real-World OpenAPI 3.1 Completeness:** Supports `"type": ["T", "null"]` and nullable `$ref`s (`anyOf: [{$ref}, {type: "null"}]`), typed `enum` constants, `additionalProperties` (`false`, `true`, or typed `map[string]V`), `allOf` struct composition, `oneOf`/`anyOf` sealed discriminated & overlap unions, and Go `json:"...,omitzero"` struct tags.
4. **Native `iter.Seq2` Streaming & Binary Downloads:** Compiles `text/event-stream` (SSE) and `application/x-ndjson` endpoints to stdlib `iter.Seq2[<Op>Response, error]` across `API`, `*Client`, and `*Server` (with `http.ResponseController` per-event flushing), plus unbuffered `io.ReadCloser` binary downloads.
5. **First-Class `securitySchemes` & Zero-`reflect` Multipart:** Generates composable `http.RoundTripper` helpers (`Bearer` with static `Token` or dynamic `TokenFunc`, `Basic`, and `header`/`query`/`cookie` API keys), pre-decode `Server.Auth` middleware honoring public `security: []` overrides, and streaming `io.Pipe` multipart encoders/decoders (including `attach://` hoisting across slices, unions, `allOf` embeds, and `map[string]InputFile`).

---

## Compiler Pipeline

```text
Upstream Vendor Docs (or hand-authored OpenAPI 3.1.0 JSON)
   │
   ▼  apic spec -format telegram/bot -in <url-or-dir> -out openapi.json
Normalized OpenAPI 3.1.0 Contract (openapi.json)
   │  • Consumable standalone by Scalar, Swagger UI, Postman/Bruno, openapi-typescript
   │  • CI breaking-change gate: apic diff -fail-on-breaking old.json new.json
   │
   ▼  //go:generate go tool apic gen -in openapi.json -out sdk_gen.go -pkg sdk
Zero-Dependency Go SDK (stdlib only, _apicRuntime isolated)
   ├── base     : Always emitted — enums, structs, unions, InputFile & symmetric API interface
   ├── client   : *http.Client wrapper, auth/server-var RoundTrippers, iter.Seq2 & io.Pipe multipart
   ├── server   : Race-free chainable http.Handler (NewServer, Auth, OnError) with 501 unwired defaults
   └── webhook  : Constant-time secret-verified webhook routes mounted directly on Server
```

---

## Quickstart (`go tool` + `//go:generate`)

### 1. Pin `apic` (and Optional `mockgen`) as Go Tools (Go 1.26+)

```bash
go get -tool github.com/gunawanwijaya/apic/cmd/apic@latest
go get -tool go.uber.org/mock/mockgen@latest
```

*(Or install globally via `go install github.com/gunawanwijaya/apic/cmd/apic@latest`.)*

### 2. Compile & Lock `openapi.json` (Skip If You Already Have OpenAPI 3.1 JSON)

```bash
go tool apic spec \
  -format telegram/bot \
  -in https://core.telegram.org/bots/api.md \
  -out ./internal/tgbot/openapi.json
```

### 3. Add `//go:generate` Directives

```go
//go:generate go tool apic gen -in openapi.json -out sdk_gen.go -pkg tasks
//go:generate go tool mockgen -typed -destination=sdk_mock_gen_test.go -package=tasks . API
package tasks
```

Run `go generate ./...` (100% offline, under 100 ms), then wire standard `net/http` primitives:

```go
// Compose standard *http.Client timeouts and generated securityScheme RoundTrippers:
cli := tasks.NewClient(&http.Client{
	Timeout:   15 * time.Second,
	Transport: tasks.BearerAuthTransport{Base: http.DefaultTransport, Token: os.Getenv("API_TOKEN")},
})

// Consume SSE / NDJSON streams via Go stdlib range-over-func (iter.Seq2):
for ev, err := range cli.StreamTaskEvents(ctx, tasks.StreamTaskEventsRequest{}) {
	if err != nil {
		return err
	}
	fmt.Println(ev.ID, ev.Title)
}

// Mount concurrency-safe Server + Auth + secret-verified Webhook (unwired routes return 501):
srv := tasks.NewServer().
	Auth(func(ctx context.Context, creds tasks.AuthCredentials) (context.Context, error) {
		return verifyJWT(ctx, creds.BearerAuth)
	}).
	OnError(func(r *http.Request, err error) {
		log.Printf("%s %s failed: %v", r.Method, r.URL.Path, err)
	}).
	Webhook(os.Getenv("WEBHOOK_SECRET"), func(ctx context.Context, evt *tasks.Task) error {
		return handleTaskWebhook(ctx, evt)
	})
http.ListenAndServe(":8080", srv)
```

---

## CLI Reference

```text
apic spec -format <format> -in <url-or-dir> -out <openapi.json>
  -format      Upstream specification format (default: "telegram/bot")
  -in          Seed URL or local shard directory
  -out         Output OpenAPI 3.1.0 JSON path (default: "openapi.json")

apic gen -in <openapi.json> -out <file_gen.go> -pkg <package> [-components <list>] [-methods <list>]
  -in          Input OpenAPI 3.1.0 JSON path (default: "openapi.json")
  -out         Output Go file path (default: "apic_gen.go")
  -pkg         Target Go package name (default: "sdk")
  -components  Optional layers: client,server,webhook, or none for contract-only (default: client,server,webhook)
  -methods     Optional operationId allowlist; tree-shakes unreachable schemas & unused imports

apic diff [-json] [-fail-on-breaking] <old.json> <new.json>
  -json              Emit machine-readable JSON diff report
  -fail-on-breaking  Exit non-zero if any breaking API change is detected

apic version
  Prints the apic module version, VCS revision, and Go toolchain version.
```

---

## Repository Structure

```text
apic/
├── doc.go                                 # Module-level GoDoc overview
├── cmd/apic/main.go                       # CLI entrypoint (`spec`, `gen`, `diff`, `version`)
├── examples/
│   ├── rest-openapi/                      # OpenAPI 3.1 CRUD + Bearer auth + SSE stream + enums + mockgen
│   └── telegram-bot/                      # Tree-shaken Telegram Bot API + streaming multipart + mockgen
├── internal/
│   ├── openapi/
│   │   ├── spec.go                        # Normalized OpenAPI 3.1.0 AST & boolean/nullable JSON codecs
│   │   ├── filter.go                      # Case-insensitive reachability tree-shaker
│   │   └── diff.go                        # Semantic breaking/non-breaking OpenAPI 3.1 diff engine
│   ├── frontend/telegram/bot/             # Concurrent HTTP/2 shard crawler & Markdown parser
│   ├── backend/golang/
│   │   ├── generate.go                    # Public Generate() API, import pruner & template executor
│   │   ├── views.go                       # Template ViewModels & typed parameter helpers
│   │   ├── build.go / schemas.go          # Struct/allOf, enum, union & nullable type builders
│   │   ├── methods.go / security.go       # REST/RPC operations, SSE/NDJSON/binary & securitySchemes
│   │   ├── multipart.go                   # Zero-reflect streaming multipart reachability & codegen
│   │   └── templates/*.go.tmpl            # Modular embedded templates for types, client, server & auth
│   └── e2e_test.go                        # Self-compiling Client <-> Server <-> Webhook E2E suite
├── Makefile                               # build, vet, test, examples, smoke-telegram, clean
└── .github/workflows/ci.yml               # Offline CI verification pipeline
```

---

## Verification

```bash
# Offline unit tests + self-compiling SDK round-trip E2E suite (-race)
make test

# Regenerate & test standalone REST and Telegram example modules
make examples

# Optional: live crawl & compile all ~600 shards from core.telegram.org
make smoke-telegram
```
