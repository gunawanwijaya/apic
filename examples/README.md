# Examples & Real-World Corpus

To keep the repository and Go module zip lean, `examples/` avoids committing multi-megabyte third-party specifications. Instead, it provides three focused assets:

| Path | Role |
| :--- | :--- |
| [`rest-openapi/`](rest-openapi) | Self-contained, offline Go module demonstrating `//go:generate`, client/server symmetry, Bearer auth, SSE `iter.Seq2` streaming, webhooks, and `mockgen` |
| [`corpus.sh`](corpus.sh) | End-to-end verification script that caches, converts, generates, `go vet`s, and `go build`s full upstream SDKs for **Petstore**, **Stripe**, **GitHub**, **OpenAI**, and **Telegram** |
| [`ref.sh`](ref.sh) | Executable `-remote-tool` fetcher template (`curl` + optional `BEARER_TOKEN` / `BASIC_AUTH`) for resolving remote `https://` `$ref`s |

---

## 1. `rest-openapi/` — Offline Full-Stack Reference Module

`examples/rest-openapi` is a standalone Go module built around the Tasks API (`openapi.json`, OpenAPI `3.1.0`) and verified under `-race` via `make examples`.

### What It Demonstrates

1. **Two-Stage `//go:generate` Pipeline (`doc.go`):**
   - `apic convert -to openapi@3.2 -in openapi.json -out openapi_gen.json` upgrades the OpenAPI `3.1.0` contract into canonical OpenAPI `3.2.1`.
   - `apic generate -in openapi_gen.json -out tasks_gen.go -pkg main` compiles the normalized contract into a single zero-dependency Go file (`API` interface, `*Client`, `*Server`, `BearerAuthTransport`, `APIError`, and `Webhook`).
   - `mockgen` generates strongly-typed mocks (`tasks_mock_gen_test.go`) directly against the emitted `API` interface.
2. **Symmetric `*Client` & `*Server` Wiring:**
   - Mounts `*Server` onto `net/http/httptest` (or any `net/http` server) with chainable atomic route handlers (`s.ListTasks(...)`, `s.CreateTask(...)`, `s.UpdateTask(...)`) and `501 Not Implemented` fallbacks for unwired routes.
   - Authenticates protected endpoints via `s.Auth(...)` paired with `BearerAuthTransport` on `*Client`.
3. **Wire Features Covered:**
   - Path, optional query (`*bool`, `*int64`, typed string enum), and header (`Idempotency-Key`) parameters.
   - `omitzero` optional fields, nullable pointer fields (`Assignee *string`), and embedded response structs.
   - Native Go `iter.Seq2[StreamTaskEventsResponse, error]` Server-Sent Events (`GET /tasks/events`) on both server and client.
   - Constant-time `X-Webhook-Secret` verification (`s.Webhook(secret, fn)`).

### Running Locally

From the repository root:

```bash
make examples
```

Or step-by-step inside `examples/rest-openapi` (keep generated files on disk to inspect `tasks_gen.go`):

```bash
cd examples/rest-openapi
go generate .
go vet .
go test -v -race .
```

---

## 2. `corpus.sh` — Real-World Upstream API Gauntlet

`examples/corpus.sh` stress-tests `apic` against five live production specifications without polluting git history. Downloaded specs are cached under `.apic-cache/corpus/` (gitignored), piped through `apic convert -to openapi@3.2 | apic generate`, and compiled in isolated temporary Go modules with `go vet ./...` and `go build ./...`.

| Target | Upstream Source | Exercises |
| :--- | :--- | :--- |
| `petstore` | Swagger `2.0` YAML (`petstore.swagger.io`) | `2.0` -> `3.2.1` upgrade, CSV query slices, inline `InputFile` multipart uploads |
| `stripe` | OpenAPI `3.0` YAML (`stripe/openapi`) | ~9.4 MB spec, dotted schema names (`apps.install`), `x-www-form-urlencoded` bodies, large `anyOf` unions |
| `github` | OpenAPI `3.1` YAML (`github/rest-api-description`) | ~16.1 MB spec, hyphenated schema/enum identifiers, YAML 1.2 plain-scalar `- ` continuations |
| `openai` | OpenAPI `3.1` YAML (`openai/openai-openapi`) | SSE `iter.Seq2` streaming, `int64`-overflowing numeric bounds, overlapping unions over defined string enums |
| `telegram` | OpenAPI `3.2.1` JSON (`cmd/hew -offline`) | 426 schemas & 194 methods, envelope unwrapping, `attach://` multipart hoisting, `-components none` contract split |

### Usage

```bash
# Run all 5 corpora (used by `make smoke-corpus` and `make pre-release`)
./examples/corpus.sh

# Run a single target during development
./examples/corpus.sh petstore   # petstore | stripe | github | openai | telegram

# Bypass .apic-cache/corpus/ and re-download fresh upstream specs
REFRESH=1 ./examples/corpus.sh all
```

### One-Liner Ad-Hoc Pipelines (With Tree-Shaking)

You can run the exact same Unix pipeline directly in your own repo—add `-methods` to tree-shake massive specs down to the operations you actually call:

```bash
# Generate a tree-shaken GitHub client for a single endpoint
curl -fsSL [https://raw.githubusercontent.com/github/rest-api-description/main/descriptions/api.github.com/api.github.com.yaml](https://raw.githubusercontent.com/github/rest-api-description/main/descriptions/api.github.com/api.github.com.yaml) \
  | go run ./cmd/apic convert -to openapi@3.2 \
  | go run ./cmd/apic generate -pkg github -components client -methods repos/get -out /tmp/github_repos_gen.go
```

---

## 3. `ref.sh` — External Remote `$ref` Fetcher (`-remote-tool`)

By design, `apic` never imports `net/http` or reads auth environment variables when bundling specs. When an OpenAPI document contains external `http://` or `https://` `$ref`s, pass `-remote-tool ./examples/ref.sh`.

`apic` invokes `./examples/ref.sh <url>`, reads the raw JSON or YAML document from `stdout`, and caches responses under `.apic-cache/refs` (pass `-refresh` to invalidate).

### Usage

```bash
chmod +x examples/ref.sh

# Public remote $ref resolution
apic convert -to openapi@3.2 -in spec.yaml -out bundled.json -remote-tool ./examples/ref.sh

# Private schema registry with Bearer token
BEARER_TOKEN="$GH_TOKEN" apic convert -to openapi@3.2 \
  -in spec.yaml \
  -out bundled.json \
  -remote-tool ./examples/ref.sh

# Basic auth + force cache refresh
BASIC_AUTH="user:pass" apic convert -to openapi@3.2 \
  -in spec.yaml \
  -out bundled.json \
  -remote-tool ./examples/ref.sh \
  -refresh
```

Because `-remote-tool` is just a standard executable contract (`<tool> <url>` -> `stdout`), you can copy `examples/ref.sh` and swap `curl` for `gh api`, `vault`, cloud KMS/OIDC helpers, or an internal corporate proxy.
