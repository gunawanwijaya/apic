# Examples

Each directory under `examples/` is a self-contained runnable example:

| Directory | Role |
| :--- | :--- |
| [`rest-openapi/`](rest-openapi/README.md) | Offline Go module demonstrating `//go:generate`, symmetric `*Client`/`*Server`, Bearer auth, SSE `iter.Seq2`, webhooks, and `mockgen` |
| [`resolver/`](resolver/README.md) | Polyglot unified `-resolver` & WASM host resolvers (`sh`, `py`, `go`, `mjs`) for local and remote `$ref`/imports |
| [`hew/`](hew/README.md) | External Telegram Bot API scraper piping OpenAPI `3.2.1` into `apic` over stdin/stdout |
| [`wasm-node/`](wasm-node/README.md) | Node.js ABI v2 smoke test and corpus benchmark against `apic.wasm` (`wasip1` reactor) |
