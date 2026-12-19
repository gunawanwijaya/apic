# `examples/rest-openapi` — Offline Full-Stack Reference Module

Standalone Go module built around the Tasks API (`openapi.json`) showing two-stage `//go:generate` (`apic convert` -> `apic generate` -> `mockgen`), symmetric `*Client`/`*Server`, Bearer auth, SSE `iter.Seq2` streaming, and webhook HMAC verification.

## Usage

```bash
cd examples/rest-openapi
go generate .
go vet ./...
go test -v -race ./...
```
