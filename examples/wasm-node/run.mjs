import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import zlib from "node:zlib";
import { createApic, OP_DIFF, OP_NORMALIZE } from "../../web/src/apic.js";

const wasmPath = path.resolve(process.env.APIC_WASM_PATH ?? ".cache/exert/bin/apic.wasm");
const wasmBytes = fs.readFileSync(wasmPath);
const wasmMod = await WebAssembly.compile(wasmBytes);
const wasiImports = WebAssembly.Module.imports(wasmMod)
  .filter((i) => i.module === "wasi_snapshot_preview1")
  .map((i) => i.name);
assert.ok(
  !wasiImports.some((n) => n.startsWith("path_")),
  `forbidden path_* WASI import detected: ${wasiImports.join(", ")}`,
);

const apic = await createApic(wasmMod);

// 1. ABI version check
const ver = apic.version();
assert.equal(ver.abi, 2);
assert.equal(ver.target, "3.2.1");

// 2. >53-bit integer guardrail (raw JSON string to bypass JS float64 literal rounding)
const bigSpec =
  '{"openapi":"3.2.1","info":{"title":"Precision","version":"1.0.0"},"paths":{},"components":{"schemas":{"CurrencyType":{"type":"integer","maximum":9999999999999999,"minimum":0},"EdgeSafe":{"type":"integer","maximum":9007199254740993,"minimum":-9007199254740993}}}}';
const bigRes = await apic.normalize(bigSpec);
assert.equal(bigRes.status, "done");
for (const tok of [
  '"maximum":9999999999999999',
  '"maximum":9007199254740993',
  '"minimum":-9007199254740993',
]) {
  assert.ok(bigRes.specText.includes(tok), `specText missing ${tok}: ${bigRes.specText}`);
}
const roundTripped = JSON.stringify(bigRes.spec);
for (const tok of [
  '"maximum":9999999999999999',
  '"maximum":9007199254740993',
  '"minimum":-9007199254740993',
]) {
  assert.ok(roundTripped.includes(tok), `roundTrip missing ${tok}: ${roundTripped}`);
}

// 3. Unified Sans-I/O need/resume coroutine (local + 2-hop remote $ref)
const l1 = apic.callRaw(OP_NORMALIZE, {
  input:
    "openapi: 3.1.0\ninfo:\n  title: LocalNeed\n  version: 1.0.0\npaths:\n  /l:\n    get:\n      operationId: getL\n      responses:\n        '200':\n          description: ok\n          content:\n            application/json:\n              schema:\n                $ref: ./defs/l.yaml\n",
}).envelope;
assert.equal(l1.data.status, "need");
assert.deepEqual(l1.data.refs, ["defs/l.yaml"]);

const l2 = await apic.normalize(
  "openapi: 3.1.0\ninfo:\n  title: LocalNeed\n  version: 1.0.0\npaths:\n  /l:\n    get:\n      operationId: getL\n      responses:\n        '200':\n          description: ok\n          content:\n            application/json:\n              schema:\n                $ref: ./defs/l.yaml\n",
  {
    resolve: async (target) => {
      assert.equal(target, "defs/l.yaml");
      return "type: string\n";
    },
  },
);
assert.equal(l2.status, "done");

// 4. Partial mode failure-only DAG check
const frag = `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/v2" xmlns:cmn="http://ex.test/cmn">
  <xs:import namespace="http://ex.test/cmn" schemaLocation="Common.xsd"/>
  <xs:complexType name="Broken"><xs:sequence><xs:element name="x" type="cmn:Money"/></xs:sequence></xs:complexType>
  <xs:complexType name="Healthy"><xs:sequence><xs:element name="id" type="xs:string"/></xs:sequence></xs:complexType>
</xs:schema>`;
const pRes = await apic.normalize(frag, {
  partial: true,
  resolve: async () => {
    throw new Error("missing");
  },
});
assert.equal(pRes.partial, true);
assert.deepEqual(pRes.graph.missing, ["Common.xsd"]);
assert.ok(pRes.spec.components.schemas.Healthy);
assert.equal(pRes.spec.components.schemas.Broken, undefined);

// 5. Diff + clear
const d = apic.callRaw(OP_DIFF, {
  base: 'openapi: 3.2.1\ninfo: {title: A, version: "1"}\npaths: {/a: {get: {operationId: a, responses: {"200": {description: ok}}}}}',
  head: 'openapi: 3.2.1\ninfo: {title: A, version: "2"}\npaths: {/b: {get: {operationId: b, responses: {"200": {description: ok}}}}}',
}).envelope;
assert.equal(d.data.has_breaking, true);
apic.clear();

// 6. Corpus normalization benchmark
const corpusCases = [
  ["rest-openapi", "examples/rest-openapi/openapi.json"],
  ["petstore", ".cache/corpus/petstore.yaml"],
  ["exert-admin", "../exert/schemas/openapi.admin.json"],
  ["openai", ".cache/corpus/openai.yaml"],
  ["stripe", ".cache/corpus/stripe.yaml"],
  ["github", ".cache/corpus/github.yaml"],
];

console.log("=== apic.wasm ABI v2 Report ===");
console.log(`WASI imports (${wasiImports.length}): ${wasiImports.join(", ")}`);
const gzipBytes = zlib.gzipSync(wasmBytes, { level: 9 }).byteLength;
const brBytes = zlib.brotliCompressSync(wasmBytes, {
  params: { [zlib.constants.BROTLI_PARAM_QUALITY]: 11 },
}).byteLength;
console.log(`Size: raw=${wasmBytes.byteLength} B (${(wasmBytes.byteLength / 1048576).toFixed(2)} MiB), gzip9=${gzipBytes} B (${(gzipBytes / 1024).toFixed(1)} KiB), br11=${brBytes} B (${(brBytes / 1024).toFixed(1)} KiB)`);
console.log("=== Corpus Normalization Benchmark (Node WASM) ===");
for (const [label, rel] of corpusCases) {
  const full = path.resolve(rel);
  if (!fs.existsSync(full)) continue;
  const raw = fs.readFileSync(full, "utf8");
  const t0 = performance.now();
  const out = await apic.normalize(raw);
  const elapsed = performance.now() - t0;
  const pathCount = Object.keys(out.spec?.paths || {}).length;
  const memMiB = (apic.memoryBytes() / 1048576).toFixed(1);
  console.log(`  ${label.padEnd(12)} src=${String(out.source_format).padEnd(11)} in=${String((Buffer.byteLength(raw) / 1024).toFixed(1)).padStart(7)} KiB paths=${String(pathCount).padStart(4)} elapsed=${elapsed.toFixed(1).padStart(7)} ms mem=${memMiB.padStart(5)} MiB`);
}
console.log("ALL WASM ABI v2 CHECKS PASSED");
