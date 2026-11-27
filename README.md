# apic — Zero-Dependency API Spec & Go SDK Compiler

[![CI](https://github.com/gunawanwijaya/apic/actions/workflows/ci.yml/badge.svg)](https://github.com/gunawanwijaya/apic/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/gunawanwijaya/apic.svg)](https://pkg.go.dev/github.com/gunawanwijaya/apic)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`apic` is a pure-Go (`stdlib`-only) compiler that parses vendor API documentation into a **normalized OpenAPI 3.1.0 contract (`openapi.json`)** and emits **single-file, zero-dependency Go SDKs** (`types`, `client`, `server`, and `webhook`) designed for `//go:generate`.

No upstream vendor specs or generated SDK blobs are tracked in this repository—`apic` ships strictly as a deterministic compiler toolchain, combining `protoc`'s IR boundary with `mockgen`'s single-file `go:generate` workflow.

---

## Why `apic` Exists

Generic OpenAPI code generators (`oapi-codegen`, `ogen`) expect clean REST specs. Real-world RPC APIs—such as the **Telegram Bot API** (sharded across ~500 Markdown pages)—trip up generic generators in four places:

1. **Unversioned Sharded Upstream Docs:** `apic spec` crawls Telegram's sharded Markdown graph (`/bots/api/types/*.md`, `/bots/api/methods/*.md`, `/bots/api/rich-messages.md`) concurrently over HTTP/2 and locks a validated OpenAPI 3.1.0 `openapi.json` stamped with `x-apic-source-sha256`. Daily `go generate` builds run **100% offline** via `apic gen`.
2. **Envelope Unwrapping & Structured Rate-Limit Errors:** Unwraps `{"ok": bool, "result": T, "parameters": {"retry_after": N}}` directly into `(T, error)` returns and typed `*APIError` values.
3. **Sealed Discriminated Unions & Polymorphic Scalars:** Compiles 20+ tagged and inline unions (`ChatMember`, `MessageOrigin`, `InputMedia`, `RichBlock`) into sealed Go variant interfaces with $O(1)$ discriminator dispatch and auto-populated wire tags, plus zero-`any` `IntOrString` and `MessageOrBool` wrappers.
4. **Automatic JSON vs. `attach://` Multipart Hoisting:** Sends `application/json` by default and switches to `multipart/form-data` only when an `InputFile` carries binary data—automatically hoisting nested media uploads (`sendMediaGroup`, `editMessageMedia`, `createNewStickerSet`) into `attach://file_N` parts.
5. **Clean Package Namespace (`_apic` Runtime Receiver):** Internal codec and multipart helpers are bound to an unexported `_apicRuntime` receiver so `gopls` autocomplete stays clean and production (`tgbot_gen.go`) + test (`tgbot_mock_gen_test.go`) files coexist in the same package without symbol collisions.

---

## Compiler Pipeline

```text
Upstream Vendor Docs (e.g. core.telegram.org/bots/api.md ~500 shards)
   │
   ▼  apic spec -format telegram/bot -in <url-or-dir> -out openapi.json
Normalized OpenAPI 3.1.0 Contract (openapi.json)
   │  • Consumable standalone by Scalar, Swagger UI, Postman/Bruno, openapi-typescript
   │
   ▼  //go:generate go tool apic gen -in openapi.json -out tgbot_gen.go -pkg tgbot
Zero-Dependency Go SDK (stdlib only)
   ├── types    : Structs, cycle-safe pointers, IntOrString, InputFile & union codecs
   ├── client   : Context-aware HTTP client with auto JSON / attach:// multipart
   ├── server   : BotServer interface + Go 1.26+ http.ServeMux mock/proxy handler
   └── webhook  : Constant-time X-Telegram-Bot-Api-Secret-Token Update handler
```

---

## Quickstart (`go tool` + `//go:generate`)

### 1. Pin `apic` as a Go Tool (Go 1.26+)

```bash
go get -tool [github.com/gunawanwijaya/apic/cmd/apic@latest](https://github.com/gunawanwijaya/apic/cmd/apic@latest)
```

*(Or install globally via `go install github.com/gunawanwijaya/apic/cmd/apic@latest`.)*

### 2. Compile & Lock `openapi.json` (Run When Adopting or Upgrading API Version)

```bash
go tool apic spec \
  -format telegram/bot \
  -in [https://core.telegram.org/bots/api.md](https://core.telegram.org/bots/api.md) \
  -out ./internal/tgbot/openapi.json
```

### 3. Add `//go:generate` Directives (`./internal/tgbot/doc.go`)

```go
package tgbot

// Production SDK (types + client + webhook) in one file; cross-package test double in its own file:
//go:generate go tool apic gen -in openapi.json -out tgbot_gen.go -pkg tgbot -components types,client,webhook
//go:generate go tool apic gen -in openapi.json -out tgbot_mock_gen.go -pkg tgbot -components mock
```

Run `go generate ./...` (100% offline, `<100 ms`):

```go
// Plug in your own *http.Client, timeouts, or OTel RoundTripper:
cli := tgbot.NewClient(token, tgbot.WithHTTPClient(myHTTPClient))

// Mount directly on your existing HTTP server or decode via io.ReaderFrom:
mux.Handle("POST /webhook/tg", tgbot.NewWebhookHandler(secret, handleUpdate))
// or inside your own handler:
var upd tgbot.Update
if err := upd.ReadRequest(r, secret); err != nil { ... }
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
  -pkg         Target Go package name (default: "tgbot")
  -components  Comma-separated: types,client,webhook,server,mock (default: "types,client,webhook")
  -methods     Optional operationId allowlist; tree-shakes unreachable schemas
```

---

## Repository Structure

```text
apic/
├── doc.go                                 # Module-level GoDoc overview
├── cmd/apic/main.go                       # CLI entrypoint (`apic spec`, `apic gen`)
├── internal/
│   ├── openapi/spec.go                    # Normalized OpenAPI 3.1.0 AST
│   ├── frontend/telegram/bot/             # Concurrent HTTP/2 shard crawler & Markdown parser
│   ├── backend/golang/
│   │   ├── doc.go                         # Backend package overview
│   │   ├── generate.go                    # Public Generate() API & template executor
│   │   ├── emitter.go                     # Schema, cycle & union ViewModel builder
│   │   ├── naming.go                      # Go identifier & initialism helpers
│   │   └── templates/                     # Embedded root, types, client, server & webhook templates
│   └── e2e_test.go                        # Self-compiling Client <-> Mock Server E2E suite
├── Makefile                               # build, vet, test, smoke-telegram, clean
└── .github/workflows/ci.yml               # Offline CI verification pipeline
```

---

## Verification

```bash
# Offline parser unit tests + self-compiling SDK round-trip E2E test (-race)
make test

# Optional: live compile & test against core.telegram.org (~500 shards in /tmp)
make smoke-telegram
```
