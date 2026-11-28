# apic — Zero-Dependency OpenAPI & Go SDK Compiler

[![CI](https://github.com/gunawanwijaya/apic/actions/workflows/ci.yml/badge.svg)](https://github.com/gunawanwijaya/apic/actions/workflows/ci.yml)
[![CodeQL](https://github.com/gunawanwijaya/apic/actions/workflows/codeql.yml/badge.svg)](https://github.com/gunawanwijaya/apic/actions/workflows/codeql.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/gunawanwijaya/apic.svg)](https://pkg.go.dev/github.com/gunawanwijaya/apic)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`apic` is a 100% pure-Go (`stdlib`-only) compiler that ingests **Swagger 2.0** and **OpenAPI 3.0 / 3.1 / 3.2.1** contracts in **JSON or YAML** (including multi-file `$ref` graphs and sharded upstream vendor docs) and emits **single-file, zero-dependency Go SDKs** (`API` interface, `*Client`, `securitySchemes` transports + `Server.Auth`, `iter.Seq2` streaming, typed RFC 9457 errors, and concurrency-safe `*Server` + `Webhook`) built for `//go:generate`.

No external dependencies exist in `go.mod` or in any generated SDK—even YAML 1.2 parsing, `$ref` bundling, form encoding, and multipart `io.Pipe` streaming are implemented in pure Go `stdlib`.

---

## Key Capabilities (`v0.4.0`)

1. **Multi-Era OpenAPI `2.0`–`3.2.1` + Native Zero-Dep YAML:** Accepts Swagger `2.0`, OpenAPI `3.0.x`, `3.1.x`, and `3.2.1` in `.json` or `.yaml` while preserving exact source property ordering. Bundles local multi-file `$ref` shards, hoists JSON Schema `$defs`, and dereferences component `parameters`, `requestBodies`, `responses`, `headers`, `pathItems`, and `mediaTypes`.
2. **REST Wire Completeness:** Supports `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, OpenAPI 3.2 `QUERY`, and `additionalOperations`; typed `path`, `query` (including CSV `explode: false`), `header`, `cookie`, and `in: "querystring"` parameters; `application/x-www-form-urlencoded` bodies; typed response headers (`ETag`, `Request-Id`, `Location`); and `time.Time` (`date-time`), civil `Date` (`date`), `[]byte` (`byte`), and `uuid` formats.
3. **Typed `4xx`/`5xx`/`default` & RFC 9457 `ProblemDetails` Errors:** Compiles documented error schemas and `application/problem+json` responses into typed Go `error` values compatible with `errors.As` symmetrically across `*Client` and `*Server`.
4. **Native `iter.Seq2` Streaming & Zero-`reflect` Multipart:** Compiles `text/event-stream` (SSE `schema` and OpenAPI 3.2 `itemSchema`), `application/x-ndjson`, `application/jsonl`, and `application/json-seq` (`0x1E`) endpoints to `iter.Seq2[<Op>Response, error]`, alongside streaming `io.Pipe` multipart uploads and `io.ReadCloser` binary downloads.
5. **First-Class `securitySchemes` & Discriminated Unions:** Emits `Bearer`, `Basic`, and `header`/`query`/`cookie` `apiKey` `http.RoundTripper`s, pre-decode `Server.Auth` middleware, and sealed `oneOf`/`anyOf` unions (including OpenAPI 3.2 `discriminator.defaultMapping` fallbacks).

---

## Quickstart (`go tool` + `//go:generate`)

### 1. Pin `apic` (and Optional `mockgen`) as Go Tools (Go 1.26+)

```bash
go get -tool [github.com/gunawanwijaya/apic/cmd/apic@latest](https://github.com/gunawanwijaya/apic/cmd/apic@latest)
go get -tool go.uber.org/mock/mockgen@latest
```

### 2. Add `//go:generate` Directives (JSON or YAML, Any OpenAPI Version)

```go
//go:generate go tool apic gen -in openapi.yaml -out sdk_gen.go -pkg tasks
//go:generate go tool mockgen -typed -destination=sdk_mock_gen_test.go -package=tasks . API
package tasks
```

Run `go generate ./...`, then compose standard `net/http` primitives:

```go
cli := tasks.NewClient(&http.Client{
	Timeout:   15 * time.Second,
	Transport: tasks.BearerAuthTransport{Base: http.DefaultTransport, Token: os.Getenv("API_TOKEN")},
})

for ev, err := range cli.StreamTaskEvents(ctx, tasks.StreamTaskEventsRequest{}) {
	if err != nil {
		var prob *tasks.ProblemDetails
		if errors.As(err, &prob) {
			log.Printf("problem %d: %s", prob.Status, prob.Detail)
		}
		return err
	}
	fmt.Println(ev.ID, ev.Title)
}
```

---

## CLI Reference

```text
apic spec    -format telegram/bot -in <url-or-dir> -out openapi.json [-target 3.2|3.1]
apic upgrade -in <spec.json|yaml> -out openapi.json [-target 3.2|3.1] [-allow-remote]
apic gen     -in <spec.json|yaml> -out apic_gen.go -pkg sdk [-components client,server,webhook|none] [-methods list] [-allow-remote]
apic diff    [-json] [-fail-on-breaking] [-allow-remote] <old.json|yaml> <new.json|yaml>
apic version
```

---

## Multi-Version Showcase Suite (`examples/`)

Each directory under `examples/` is an isolated, offline Go module tested under `-race` via `make examples`:

| Example | Spec Dialect | Features Demonstrated |
| :--- | :--- | :--- |
| [`examples/rest-openapi`](examples/rest-openapi) | OpenAPI `3.1.0` JSON | Baseline CRUD, Bearer auth, SSE `iter.Seq2`, nullable fields, webhook & `mockgen` |
| [`examples/swagger2-petstore`](examples/swagger2-petstore) | Swagger `2.0` YAML | `apic upgrade` -> `apic gen`, `definitions`, CSV query slices, `apiKey` auth, typed `404` & `mockgen` |
| [`examples/stripe-checkout`](examples/stripe-checkout) | OpenAPI `3.0.3` YAML | `application/x-www-form-urlencoded`, HTTP Basic auth, `Idempotency-Key`, typed `Request-Id` response header & `400` error |
| [`examples/github-rest`](examples/github-rest) | OpenAPI `3.1.0` Multi-File YAML | Cross-file `./schemas/*.yaml` `$ref` bundling, `time.Time`, `ETag` response header & `-methods` tree-shaking |
| [`examples/openai-responses`](examples/openai-responses) | OpenAPI `3.2.1` YAML | SSE `itemSchema` streaming, HTTP `QUERY` verb, `discriminator.defaultMapping` fallback & RFC 9457 `ProblemDetails` |

---

## Verification & Quality Gates

Every commit enforces zero external dependencies in `go.mod`, `gofmt` (Go 1.26), `<= 450` LOC per file, `>= 80%` statement coverage per file (`>= 85%` total), `golangci-lint` v2, and CodeQL:

```bash
make pre-commit   # gofmt, zero-dep go.mod, <=450 LOC ceiling, go vet, golangci-lint
make cover        # race-enabled per-file coverage leaderboard (>=80% gate)
make examples     # go generate + go vet + go test -race across all 5 showcase modules
make fuzz         # fuzz YAML, OpenAPI upgrader/diff, and Go codegen
```
