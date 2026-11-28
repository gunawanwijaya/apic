# apic — Zero-Dependency API Spec & Go SDK Compiler

[![CI](https://github.com/gunawanwijaya/apic/actions/workflows/ci.yml/badge.svg)](https://github.com/gunawanwijaya/apic/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/gunawanwijaya/apic.svg)](https://pkg.go.dev/github.com/gunawanwijaya/apic)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`apic` is a pure-Go (`stdlib`-only) compiler that parses OpenAPI 3.1.0 contracts—and sharded upstream vendor documentation—into **single-file, zero-dependency Go SDKs** (schemas + symmetric `API` contract, `Client`, and concurrency-safe `Server` + `Webhook`) designed for `//go:generate`.

No upstream vendor specs or generated SDK blobs are tracked in the root module—`apic` ships strictly as a deterministic compiler toolchain, combining `protoc`'s IR boundary with `mockgen`'s single-file `go:generate` workflow.

---

## Why `apic` Exists

Generic OpenAPI code generators (`oapi-codegen`, `ogen`) pull heavy dependency trees or choke on polymorphic RPC specs. `apic` handles both **standard multi-verb REST** and **gnarly RPC APIs** (such as the ~600-shard **Telegram Bot API**) in pure `stdlib`:

1. **Sharded Upstream Docs to Locked OpenAPI 3.1.0:** `apic spec` crawls sharded Markdown graphs concurrently over HTTP/2 with exponential backoff on transient `429`/`5xx` errors, locking a validated `openapi.json` stamped with `x-apic-source-sha256`. Daily `go generate` builds run **100% offline** via `apic gen`.
2. **Symmetric REST + RPC `API` Contract (`mockgen`-Ready):** Compiles `GET`, `POST`, `PUT`, `PATCH`, and `DELETE` operations—binding `path`, `query`, and `header` parameters alongside request bodies onto uniform `<Op>Request` and `<Op>Response` (`200`/`201`/`204`) structs on a single `API` interface.
3. **`omitzero` Semantics & Envelope Unwrapping:** Emits Go `json:"...,omitzero"` struct tags (preserving empty `[]` slices while omitting `nil`) and unwraps RPC envelopes (`{"ok": bool, "result": T}`) into typed responses and `*APIError` values (unwrapped via `errors.As`).
4. **Mixed `oneOf` & Sealed Discriminated Unions:** Compiles tagged, overlap, and recursive mixed scalar/array/object unions (`ChatMember`, `InputMedia`, `RichText`) into sealed Go variant interfaces with single-pass wire discriminator injection, plus inline `oneOf` wrappers (`Int64OrString`, `InputFileOrString`).
5. **Streaming `io.Pipe` Multipart (Zero `reflect`):** Generates compile-time multipart encoders/decoders that stream `InputFile` uploads over `io.Pipe` and automatically hoist nested uploads (`sendMediaGroup`) into `attach://file_N` parts without buffering files in RAM or using runtime `reflect`.

---

## Compiler Pipeline

```text
Upstream Vendor Docs (or hand-authored OpenAPI 3.1.0 JSON)
   │
   ▼  apic spec -format telegram/bot -in <url-or-dir> -out openapi.json
Normalized OpenAPI 3.1.0 Contract (openapi.json)
   │  • Consumable standalone by Scalar, Swagger UI, Postman/Bruno, openapi-typescript
   │
   ▼  //go:generate go tool apic gen -in openapi.json -out tgbot_gen.go -pkg tgbot
Zero-Dependency Go SDK (stdlib only, _apicRuntime isolated)
   ├── base     : Always emitted — structs (omitzero), unions, InputFile & symmetric API interface
   ├── client   : *http.Client wrapper, host/path ServerVarTransport & io.Pipe multipart streaming
   ├── server   : Race-free chainable http.Handler (NewServer, OnError) with 501 unwired defaults
   └── webhook  : Constant-time secret-verified webhook routes mounted directly on Server
```

---

## Quickstart (`go tool` + `//go:generate`)

### 1. Pin `apic` (and Optional `mockgen`) as Go Tools (Go 1.26+)

```bash
go get -tool [github.com/gunawanwijaya/apic/cmd/apic@latest](https://github.com/gunawanwijaya/apic/cmd/apic@latest)
go get -tool go.uber.org/mock/mockgen@latest
```

*(Or install globally via `go install github.com/gunawanwijaya/apic/cmd/apic@latest`.)*

### 2. Compile & Lock `openapi.json` (Skip If You Already Have OpenAPI 3.1 JSON)

```bash
go tool apic spec \
  -format telegram/bot \
  -in [https://core.telegram.org/bots/api.md](https://core.telegram.org/bots/api.md) \
  -out ./internal/tgbot/openapi.json
```

### 3. Add `//go:generate` Directives (`./internal/tgbot/doc.go`)

```go
//go:generate go tool apic gen -in openapi.json -out tgbot_gen.go -pkg tgbot -methods getMe,sendMessage,sendPhoto
//go:generate go tool mockgen -typed -destination=tgbot_mock_gen_test.go -package=tgbot . API
package tgbot
```

Run `go generate ./...` (100% offline, `<100 ms`), then wire standard `net/http` primitives:

```go
// Compose standard *http.Client timeouts and http.RoundTripper stacks:
hc := &http.Client{
	Timeout: 15 * time.Second,
	Transport: tgbot.ServerVarTransport{
		Base: http.DefaultTransport,
		Vars: map[string]string{"token": os.Getenv("TELEGRAM_BOT_TOKEN")},
	},
}
cli := tgbot.NewClient(hc)

resp, err := cli.SendMessage(ctx, tgbot.SendMessageRequest{
	ChatID: &tgbot.Int64OrString{Int64: new(int64(42))},
	Text:   "hello from apic",
})

// Mount concurrency-safe Server + secret-verified Webhook (unwired routes return 501):
srv := tgbot.NewServer().
	OnError(func(r *http.Request, err error) {
		log.Printf("%s %s failed: %v", r.Method, r.URL.Path, err)
	}).
	Webhook(os.Getenv("TELEGRAM_WEBHOOK_SECRET"), func(ctx context.Context, upd *tgbot.Update) error {
		return handleUpdate(ctx, cli, upd)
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
```

---

## Repository Structure

```text
apic/
├── doc.go                                 # Module-level GoDoc overview
├── cmd/apic/main.go                       # CLI entrypoint (`apic spec`, `apic gen`)
├── examples/
│   ├── rest-openapi/                      # Full CRUD OpenAPI 3.1 REST + params + webhook + mockgen
│   └── telegram-bot/                      # Tree-shaken Telegram Bot API + streaming multipart + mockgen
├── internal/
│   ├── openapi/
│   │   ├── spec.go                        # Normalized OpenAPI 3.1.0 AST
│   │   └── filter.go                      # Case-insensitive reachability tree-shaker
│   ├── frontend/telegram/bot/             # Concurrent HTTP/2 shard crawler & Markdown parser
│   ├── backend/golang/
│   │   ├── doc.go                         # Backend package overview
│   │   ├── generate.go                    # Public Generate() API, import pruner & template executor
│   │   ├── emitter.go                     # Schema, parameter, multipart & union ViewModel builder
│   │   ├── naming.go                      # Go identifier & initialism helpers
│   │   └── templates/                     # Embedded root, types, client & server templates
│   └── e2e_test.go                        # Self-compiling Client <-> Server <-> Webhook E2E suite
├── Makefile                               # build, vet, test, examples, smoke-telegram, clean
└── .github/workflows/ci.yml               # Offline CI verification pipeline
```

---

## Verification

```bash
# Offline unit tests + self-compiling SDK round-trip E2E suite (-race)
make test

# Regenerate & test standalone REST example module
make examples

# Optional: live crawl & compile all ~600 shards from core.telegram.org
make smoke-telegram
```
