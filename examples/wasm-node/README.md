# `examples/wasm-node` — ABI v2 WASM Smoke & Corpus Benchmark

Exercises `apic.wasm` (`GOOS=wasip1 GOARCH=wasm -buildmode=c-shared`) using the uniform ABI v2 host loader (`memory`, `alloc`, `dealloc`, `apic_call`, `_initialize`), including multi-file virtual `$ref`s, Sans-I/O `need`/`resume` remote `$ref`s, semantic diffing, and real-world corpus latency/size measurements.

## Usage

```bash
make wasm
node examples/wasm-node/run.mjs
```
