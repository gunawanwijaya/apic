# `examples/resolver` — Unified External `$ref` / Import Resolvers

`apic` is strictly Sans-I/O for composite schemas: implicit local directory reads and direct HTTP fetches are forbidden. Every external `$ref` (local path, relative path, or URL) is delegated as a canonical string to a user-defined resolver.

| File | Runtime | Contract |
| :--- | :--- | :--- |
| [`resolve.sh`](resolve.sh) | POSIX `bash` + `curl` | CLI `-resolver ./examples/resolver/resolve.sh` (`<script> <target>` -> stdout) |
| [`resolve.py`](resolve.py) | Python 3 stdlib | CLI `-resolver ./examples/resolver/resolve.py` (`<script> <target>` -> stdout) |
| [`go/main.go`](go/main.go) | Go stdlib (0 deps) | CLI `-resolver .cache/exert/bin/resolver` (compiled binary) |
| [`resolve.mjs`](resolve.mjs) | Node.js / JS Host | WASM ABI v2 `OP_NORMALIZE` / `OP_RESUME` (`refs` -> `resolved` / `failed`) |

## Common Environment Variables

* `RESOLVER_ROOT` (default `.`): Containment root for local files. Symlinks and `..` escapes outside `RESOLVER_ROOT` are rejected.
* `RESOLVER_BASE` (default `.`): Relative starting directory inside `RESOLVER_ROOT` (useful for cross-folder archives such as `RESOLVER_ROOT=.cache/corpus/ICCP_WSDL_XSD RESOLVER_BASE=Feb25_ICCP_XSD`).
* `RESOLVER_ALLOW_HTTP=1`: Opt-in flag enabling `http://` and `https://` fetches.
* `BEARER_TOKEN` / `BASIC_AUTH`: Optional HTTP auth headers (`Authorization: Bearer ...` or `user:pass`).
* `RESOLVER_CACHE_DIR` / `RESOLVER_REFRESH=1`: Optional SHA-256 disk cache for remote URLs.

## Examples

```bash
# Local composite spec using shell or Python resolver
RESOLVER_ROOT=./my-specs apic convert -to openapi@3.2 -in ./my-specs/root.yaml -resolver ./examples/resolver/resolve.sh
RESOLVER_ROOT=./my-specs apic convert -to openapi@3.2 -in ./my-specs/root.yaml -resolver ./examples/resolver/resolve.py

# Go binary resolver with remote auth + disk cache
go build -o .cache/exert/bin/resolver ./examples/resolver/go
RESOLVER_ALLOW_HTTP=1 RESOLVER_CACHE_DIR=.cache/refs BEARER_TOKEN=... \
  apic convert -to openapi@3.2 -in spec.yaml -resolver .cache/exert/bin/resolver

# WASM ABI v2 JS host resolver
make wasm
RESOLVER_ROOT=./my-specs node examples/resolver/resolve.mjs ./my-specs/root.yaml
```
