# apic — Zero-Dependency API Spec & Go SDK Compiler

[![CI](https://github.com/gunawanwijaya/apic/actions/workflows/ci.yml/badge.svg)](https://github.com/gunawanwijaya/apic/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/gunawanwijaya/apic.svg)](https://pkg.go.dev/github.com/gunawanwijaya/apic)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`apic` is a pure-Go (`stdlib`-only) compiler that parses vendor API documentation into a **normalized OpenAPI 3.1.0 contract (`openapi.json`)** and emits **single-file, zero-dependency Go SDKs** (schemas + symmetric `API` contract, `Client`, and chainable `Server` + `Webhook`) designed for `//go:generate`.

No upstream vendor specs or generated SDK blobs are tracked in the root module—`apic` ships strictly as a deterministic compiler toolchain, combining `protoc`'s IR boundary with `mockgen`'s single-file `go:generate` workflow.

---

## Why `apic` Exists

Generic OpenAPI code generators (`oapi-codegen`, `ogen`) expect clean REST specs. Real-world RPC APIs—such as the **Telegram Bot API** (sharded across ~600 Markdown pages)—trip up generic generators in five places:

1. **Unversioned Sharded Upstream Docs:** `apic spec` crawls sharded Markdown graphs (`/bots/api/types/*.md`, `/bots/api/methods/*.md`, `/bots/api/rich-messages.md`) concurrently over HTTP/2 with automatic retry on transient `429`/`5xx` errors, locking a validated OpenAPI 3.1.0 `openapi.json` stamped with `x-apic-source-sha256`. Daily `go generate` builds run **100% offline** via `apic gen`.
2. **Symmetric `API` Contract (`mockgen`-Ready):** Every operation compiles to uniform `<Op>Request` and `<Op>Response` structs on a single `API` interface implemented by `*Client`, accepted by `NewServer(impl ...API)`, and directly mockable via `mockgen -typed . API`.
3. **Envelope Unwrapping & Structured Rate-Limit Errors:** Unwraps `{"ok": bool, "result": T, "parameters": {"retry_after": N}}` directly into typed `<Op>Response` structs and `*APIError` values.
4. **Sealed Discriminated Unions & Inline `oneOf` Wrappers:** Compiles tagged and overlap unions (`ChatMember`, `MessageOrigin`, `InputMedia`, `RichBlock`) into sealed Go variant interfaces with auto-populated wire tags, plus zero-`any` inline `oneOf` wrappers (`Int64OrString`, `InputFileOrString`, `MessageOrBool`).
5. **Automatic JSON vs. `attach://` Multipart Hoisting & Clean Namespace:** Sends `application/json` by default and switches to `multipart/form-data` only when an `InputFile` carries an `io.Reader`—automatically hoisting nested uploads (`sendMediaGroup`, `editMessageMedia`, `createNewStickerSet`) into `attach://file_N` parts. All internal helpers hang off a single unexported `_apicRuntime` receiver so `gopls` autocomplete stays clean.

---

## Compiler Pipeline

```text
Upstream Vendor Docs (e.g. core.telegram.org/bots/api.md)
   │
   ▼  apic spec -format telegram/bot -in <url-or-dir> -out openapi.json
Normalized OpenAPI 3.1.0 Contract (openapi.json)
   │  • Consumable standalone by Scalar, Swagger UI, Postman/Bruno, openapi-typescript
   │
   ▼  //go:generate go tool apic gen -in openapi.json -out tgbot_gen.go -pkg tgbot
Zero-Dependency Go SDK (stdlib only)
   ├── base     : Always emitted — structs, cycle-safe pointers, unions, InputFile & API interface
   ├── client   : Thin *http.Client wrapper, ServerVarTransport & auto JSON / attach:// multipart
   ├── server   : Chainable http.Handler (NewServer) returning 501 Not Implemented for unwired routes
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

### 2. Compile & Lock `openapi.json` (When Adopting or Upgrading API Version)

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

// Mount chainable Server + constant-time secret-verified Webhook (unwired routes return 501):
srv := tgbot.NewServer().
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
  -methods     Optional operationId allowlist; tree-shakes unreachable schemas & unused multipart imports
```

---

## Repository Structure

```text
apic/
├── doc.go                                 # Module-level GoDoc overview
├── cmd/apic/main.go                       # CLI entrypoint (`apic spec`, `apic gen`)
├── examples/
│   ├── rest-openapi/                      # Plain OpenAPI 3.1 REST + webhook + mockgen example
│   └── telegram-bot/                      # Tree-shaken Telegram Bot API + multipart + mockgen example
├── internal/
│   ├── openapi/
│   │   ├── spec.go                        # Normalized OpenAPI 3.1.0 AST
│   │   └── filter.go                      # Reachability tree-shaker for -methods & webhooks
│   ├── frontend/telegram/bot/             # Concurrent HTTP/2 shard crawler & Markdown parser
│   ├── backend/golang/
│   │   ├── doc.go                         # Backend package overview
│   │   ├── generate.go                    # Public Generate() API, import pruner & template executor
│   │   ├── emitter.go                     # Schema, cycle & union ViewModel builder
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

# Regenerate & test standalone example modules
make examples

# Optional: live crawl & test against core.telegram.org
make smoke-telegram
```
