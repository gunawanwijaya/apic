# Architecture

`apic` is a single-module, zero-direct-dependency Go compiler (`stdlib`-only) built from `./cmd/apic` into two targets: the native CLI (`//go:build !wasm`) and the `wasip1` reactor `apic.wasm` (`//go:build wasm`).

## Two-Stage Pipeline

```text
Swagger 2.0 / OpenAPI 3.0–3.2 / WSDL 1.1 / XSD 1.0
        │
        ▼  apic convert -to openapi@3.2  (strict Sans-I/O + optional -resolver / -partial / -graph)
Canonical OpenAPI 3.2.1 JSON/YAML
        │
        ├──► apic generate  ──► single-file *_gen.go  (CLI / native only)
        └──► WASM ABI v2    ──► Inspector / Node / Browser (convert, diff, need/resume)
```

1. **Normalization (`convert`):** Parses JSON or YAML 1.2 (or auto-detected XML for WSDL/XSD), upgrades dialects to OpenAPI `3.2.1` (or `3.1`), resolves external references through an explicit resolver, and optionally writes a dependency/failure DAG (`-graph`).
2. **Code Generation (`generate`, native only):** Compiles strict OpenAPI `3.2.x` into a single `gofmt`-formatted `*_gen.go` containing structs/unions/enums, a symmetric `API` interface, `*Client`, `http.RoundTripper` auth transports, typed errors (including RFC 9457 `ProblemDetails`), `*Server`, and webhook handlers. `-methods` tree-shakes unreachable schemas and transports; `-components` selects `client`, `server`, `webhook`, or `none`.

## Sans-I/O Boundary & WASM Purity

* Compilation never performs implicit directory traversal, network fetches, or credential reads.
* External local and remote `$ref` / XSD imports route through `-resolver <cmd>` (CLI) or the `need`/`resume` host protocol (WASM ABI v2). See `examples/resolver/` for `sh`, `py`, `go`, and `mjs` implementations.
* `x02.wasm_purity` enforces that `GOOS=wasip1 GOARCH=wasm go list` for `./cmd/apic` imports **none** of: `internal/backend/*`, `internal/termui`, `internal/exert`, `go/*`, `text/template`, `html/template`, `flag`, `log/slog`, `net/http`, `os/exec`, `os/signal`, or `testing`.
* Spec diffing (`internal/openapi/diff_*.go`) is exposed through WASM ABI v2 and the Inspector UI (not as a separate CLI subcommand).

## WSDL 1.1 / XSD 1.0 Mapping Invariants

* Auto-detected by leading `<`; supports SOAP 1.1/1.2 (`document/literal`) and standalone XSD 1.0, emitting `x-soap` metadata.
* Fails closed on `rpc/encoded`, `xs:redefine`, and WSDL 2.0.
* **`xs:union` -> `anyOf`:** W3C XSD permits overlapping union member types; emitting inclusive `anyOf` avoids false XOR failures (`Value matches 2 branches in oneOf`). Regression-locked by `StateUnion` in `internal/wsdl/wsdl_test.go`.
* **`xs:choice` -> `oneOf`:** Mutually exclusive choices emit `oneOf` (including `oneOf` nested inside `allOf` when mixed with sequence properties).
* **Attributes & `simpleContent`:** Mapped with `xml.attribute: true` and `xml.nodeType: "text"` (often wrapped in single-branch `allOf` referencing the underlying simple type).

<!-- architecture.md -->
## Decisions (`.exert.jsonl`)

| ID | Date | Decision | Rationale |
| :--- | :--- | :--- | :--- |
| `adr.001` | `2026-12-19` | Single .cache/ ephemeral directory and internal/exert toolchain | Keep Go ./... oblivious to build/corpus artifacts via root .cache/ and keep non-releasable gate helpers tested and linted in internal/exert. |
| `adr.002` | `2026-12-20` | Single cmd/apic entrypoint for CLI and WASM ABI v2 | Build native CLI and wasip1 reactor from ./cmd/apic via Go architecture build tags (//go:build !wasm vs //go:build wasm) backed by pure internal/wasm. |
| `adr.003` | `2026-12-21` | Strictly Sans-I/O compilation with explicit unified resolver | Forbid implicit directory/network/credential reads during compilation; route all external local and remote refs through -resolver <cmd> (CLI) or need/resume (WASM ABI v2). |
| `adr.004` | `2026-12-21` | WSDL 1.1 / XSD 1.0 mapping with inclusive anyOf unions | Compile SOAP 1.1/1.2 document/literal WSDLs and standalone XSDs to OpenAPI 3.2.1; emit anyOf for xs:union so overlapping member types validate per W3C XSD rules while keeping oneOf for xs:choice. |
| `adr.005` | `2026-12-21` | OPFS default-ON Inspector and 288 KiB shell ceiling | Persist loaded workspace and active selection in OPFS with unified Clear Workspace reset; emit a single self-contained inspector.min.html (+ apic.wasm) under a 288 KiB (294912 B) shell ceiling. |
| `adr.006` | `2026-12-21` | Single-source .exert.jsonl budgets and synced doc markers | Bind every ceiling via flat scalar budget_* facts in .exert.jsonl and sync README.md, QUALITY.md, and docs/*.md marker blocks via x07.docs_sync. |
<!-- /architecture.md -->
