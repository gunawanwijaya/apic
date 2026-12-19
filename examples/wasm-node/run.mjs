import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import zlib from "node:zlib";

const wasmPath =
  process.env.APIC_WASM_PATH ??
  path.resolve(".cache/exert/bin/apic.wasm");

if (!fs.existsSync(wasmPath)) {
  console.error("Missing wasm artifact at " + wasmPath + ". Run 'make wasm' first.");
  process.exit(1);
}

const OP_ABI_VERSION = 0;
const OP_NORMALIZE = 1;
const OP_RESUME = 2;
const OP_DIFF = 3;
const OP_CLEAR = 4;

const encoder = new TextEncoder();
const decoder = new TextDecoder();

function createWasiShim(getMemory) {
  const EBADF = 8;
  const ENOSYS = 52;
  const base = {
    args_sizes_get(argcPtr, argvBufSizePtr) {
      const dv = new DataView(getMemory().buffer);
      dv.setUint32(argcPtr, 0, true);
      dv.setUint32(argvBufSizePtr, 0, true);
      return 0;
    },
    args_get() {
      return 0;
    },
    environ_sizes_get(countPtr, bufSizePtr) {
      const dv = new DataView(getMemory().buffer);
      dv.setUint32(countPtr, 0, true);
      dv.setUint32(bufSizePtr, 0, true);
      return 0;
    },
    environ_get() {
      return 0;
    },
    clock_time_get(id, _precision, outPtr) {
      const dv = new DataView(getMemory().buffer);
      const ns =
        id === 0
          ? BigInt(Date.now()) * 1000000n
          : BigInt(Math.round(performance.now() * 1e6));
      dv.setBigUint64(outPtr, ns, true);
      return 0;
    },
    random_get(bufPtr, bufLen) {
      const view = new Uint8Array(getMemory().buffer, bufPtr, bufLen);
      globalThis.crypto.getRandomValues(view);
      return 0;
    },
    fd_write(fd, iovsPtr, iovsLen, nwrittenPtr) {
      const dv = new DataView(getMemory().buffer);
      const mem = new Uint8Array(getMemory().buffer);
      let written = 0;
      for (let i = 0; i < iovsLen; i++) {
        const ptr = dv.getUint32(iovsPtr + i * 8, true);
        const len = dv.getUint32(iovsPtr + i * 8 + 4, true);
        if (fd === 1 || fd === 2) {
          const text = decoder.decode(mem.subarray(ptr, ptr + len));
          if (fd === 2) process.stderr.write(text);
        }
        written += len;
      }
      dv.setUint32(nwrittenPtr, written, true);
      return 0;
    },
    fd_fdstat_get(fd, statPtr) {
      if (fd > 2) return EBADF;
      const dv = new DataView(getMemory().buffer);
      dv.setUint8(statPtr, 2); // CHARACTER_DEVICE
      dv.setUint16(statPtr + 2, 0, true);
      dv.setBigUint64(statPtr + 8, 0n, true);
      dv.setBigUint64(statPtr + 16, 0n, true);
      return 0;
    },
    fd_prestat_get() {
      return EBADF;
    },
    fd_prestat_dir_name() {
      return EBADF;
    },
    fd_close() {
      return 0;
    },
    fd_seek() {
      return ENOSYS;
    },
    fd_read() {
      return ENOSYS;
    },
    poll_oneoff(inPtr, outPtr, nsubscriptions, neventsPtr) {
      const dv = new DataView(getMemory().buffer);
      for (let i = 0; i < nsubscriptions; i++) {
        const subOff = inPtr + i * 48;
        const evOff = outPtr + i * 32;
        const userdata = dv.getBigUint64(subOff, true);
        const tag = dv.getUint8(subOff + 8);
        dv.setBigUint64(evOff, userdata, true);
        dv.setUint16(evOff + 8, 0, true);
        dv.setUint8(evOff + 10, tag);
      }
      dv.setUint32(neventsPtr, nsubscriptions, true);
      return 0;
    },
    sched_yield() {
      return 0;
    },
    proc_exit(code) {
      throw new Error("wasi proc_exit(" + code + ")");
    },
  };
  return new Proxy(base, {
    get(target, prop) {
      if (prop in target) return target[prop];
      return () => ENOSYS;
    },
  });
}

const wasmBytes = fs.readFileSync(wasmPath);
const mod = await WebAssembly.compile(wasmBytes);
const importsList = WebAssembly.Module.imports(mod);
const needsWasi = importsList.some((i) => i.module === "wasi_snapshot_preview1");

let memory = null;
const importObj = needsWasi
  ? { wasi_snapshot_preview1: createWasiShim(() => memory) }
  : {};

const instance = await WebAssembly.instantiate(mod, importObj);
memory = instance.exports.memory;
if (typeof instance.exports._initialize === "function") {
  instance.exports._initialize();
}

const { alloc, dealloc, apic_call } = instance.exports;
assert.equal(typeof alloc, "function", "missing alloc export");
assert.equal(typeof dealloc, "function", "missing dealloc export");
assert.equal(typeof apic_call, "function", "missing apic_call export");

function callRaw(opcode, payload) {
  const text = typeof payload === "string" ? payload : JSON.stringify(payload);
  const raw = text.length > 0 ? encoder.encode(text) : new Uint8Array(0);
  const inPtr = raw.length > 0 ? alloc(raw.length) : 0;
  if (raw.length > 0) {
    assert.ok(inPtr !== 0, "alloc returned 0");
    new Uint8Array(memory.buffer, inPtr, raw.length).set(raw);
  }

  let packed;
  try {
    packed = BigInt.asUintN(64, BigInt(apic_call(opcode, inPtr, raw.length)));
  } finally {
    if (raw.length > 0) dealloc(inPtr, raw.length);
  }
  assert.ok(packed !== 0n, "apic_call returned fatal 0n sentinel");

  const outPtr = Number((packed >> 32n) & 0xffffffffn);
  const outLen = Number(packed & 0xffffffffn);
  let outBytes;
  try {
    outBytes = new Uint8Array(memory.buffer, outPtr, outLen).slice();
  } finally {
    if (outLen > 0) dealloc(outPtr, outLen);
  }
  return JSON.parse(decoder.decode(outBytes));
}

// 1. Version handshake
const ver = callRaw(OP_ABI_VERSION, "");
assert.equal(ver.data.abi, 2);
assert.equal(ver.data.target, "3.2.1");

// 2. Virtual multi-file $ref normalization
const vRes = callRaw(OP_NORMALIZE, {
  input:
    "openapi: 3.0.3\ninfo:\n  title: Virtual\n  version: 1.0.0\npaths:\n  /p:\n    get:\n      operationId: getP\n      responses:\n        '200':\n          description: ok\n          content:\n            application/json:\n              schema:\n                $ref: ./defs/p.yaml\n",
  files: {
    "defs/p.yaml": "type: object\nproperties:\n  id:\n    type: string\n",
  },
});
assert.equal(vRes.data.status, "done");
assert.equal(vRes.data.spec.openapi, "3.2.1");

// 3. Unified Sans-I/O need/resume coroutine (local + 2-hop remote $ref)
const l1 = callRaw(OP_NORMALIZE, {
  input:
    "openapi: 3.1.0\ninfo:\n  title: LocalNeed\n  version: 1.0.0\npaths:\n  /l:\n    get:\n      operationId: getL\n      responses:\n        '200':\n          description: ok\n          content:\n            application/json:\n              schema:\n                $ref: ./defs/l.yaml\n",
});
assert.equal(l1.data.status, "need");
assert.deepEqual(l1.data.refs, ["defs/l.yaml"]);
const l2 = callRaw(OP_RESUME, {
  session: l1.data.session,
  resolved: { "defs/l.yaml": "type: string\n" },
});
assert.equal(l2.data.status, "done");

const r1 = callRaw(OP_NORMALIZE, {
  input:
    "openapi: 3.1.0\ninfo:\n  title: Remote\n  version: 1.0.0\npaths:\n  /r:\n    get:\n      operationId: getR\n      responses:\n        '200':\n          description: ok\n          content:\n            application/json:\n              schema:\n                $ref: https://example.test/a.yaml\n",
});
assert.equal(r1.data.status, "need");
assert.deepEqual(r1.data.refs, ["https://example.test/a.yaml"]);

const r2 = callRaw(OP_RESUME, {
  session: r1.data.session,
  resolved: {
    "https://example.test/a.yaml": "type: object\nproperties:\n  b:\n    $ref: ./b.yaml\n",
  },
});
assert.equal(r2.data.status, "need");
assert.deepEqual(r2.data.refs, ["https://example.test/b.yaml"]);

const r3 = callRaw(OP_RESUME, {
  session: r2.data.session,
  resolved: {
    "https://example.test/b.yaml": "type: integer\n",
  },
});
assert.equal(r3.data.status, "done");
assert.equal(r3.data.spec.openapi, "3.2.1");

// 3b. WSDL 1.1 need/resume coroutine
const w1 = callRaw(OP_NORMALIZE, {
  input:
    '<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/" xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/wsdl/soap/" xmlns:tns="http://ex.test/s" targetNamespace="http://ex.test/s"><wsdl:types><xs:schema><xs:import namespace="http://ex.test/s" schemaLocation="types.xsd"/></xs:schema></wsdl:types><wsdl:message name="Req"><wsdl:part name="p" element="tns:Ping"/></wsdl:message><wsdl:message name="Res"><wsdl:part name="p" element="tns:Pong"/></wsdl:message><wsdl:portType name="PT"><wsdl:operation name="Ping"><wsdl:input message="tns:Req"/><wsdl:output message="tns:Res"/></wsdl:operation></wsdl:portType><wsdl:binding name="B" type="tns:PT"><soap:binding style="document" transport="http://schemas.xmlsoap.org/soap/http"/><wsdl:operation name="Ping"><soap:operation soapAction=""/><wsdl:input><soap:body use="literal"/></wsdl:input><wsdl:output><soap:body use="literal"/></wsdl:output></wsdl:operation></wsdl:binding></wsdl:definitions>',
});
assert.equal(w1.data.status, "need");
assert.deepEqual(w1.data.refs, ["types.xsd"]);
const w2 = callRaw(OP_RESUME, {
  session: w1.data.session,
  resolved: {
    "types.xsd":
      '<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/s"><xs:element name="Ping" type="xs:string"/><xs:element name="Pong" type="xs:string"/></xs:schema>',
  },
});
assert.equal(w2.data.status, "done");
assert.equal(w2.data.source_format, "wsdl@1.1");
assert.equal(w2.data.spec.openapi, "3.2.1");

// 4. Semantic diff + OP_CLEAR
const diffRes = callRaw(OP_DIFF, {
  base: JSON.stringify(vRes.data.spec),
  head: JSON.stringify(r3.data.spec),
});
assert.equal(diffRes.data.has_breaking, true);
const clearRes = callRaw(OP_CLEAR, "");
assert.equal(clearRes.data.active, 0);

// 5. Size report (raw / gzip -9 / brotli -11) + WASI imports + Corpus benchmark
const gzBytes = zlib.gzipSync(wasmBytes, { level: 9 });
const brBytes = zlib.brotliCompressSync(wasmBytes, {
  params: { [zlib.constants.BROTLI_PARAM_QUALITY]: 11 },
});

console.log("=== apic.wasm ABI v2 Report ===");
console.log("WASI imports (" + importsList.length + "): " + importsList.map((i) => i.name).join(", "));
console.log(
  "Size: raw=" +
    wasmBytes.length +
    " B (" +
    (wasmBytes.length / 1048576).toFixed(2) +
    " MiB), gzip9=" +
    gzBytes.length +
    " B (" +
    (gzBytes.length / 1024).toFixed(1) +
    " KiB), br11=" +
    brBytes.length +
    " B (" +
    (brBytes.length / 1024).toFixed(1) +
    " KiB)"
);

const corpus = [
  ["rest-openapi", "examples/rest-openapi/openapi.json"],
  ["petstore", ".cache/corpus/petstore.yaml"],
  ["exert-admin", "../exert/schemas/openapi.admin.json"],
  ["openai", ".cache/corpus/openai.yaml"],
  ["stripe", ".cache/corpus/stripe.yaml"],
  ["github", ".cache/corpus/github.yaml"],
];

console.log("=== Corpus Normalization Benchmark (Node WASM) ===");
for (const [name, rel] of corpus) {
  const p = path.resolve(rel);
  if (!fs.existsSync(p)) {
    console.log("  " + name + ": (skipped, missing " + rel + ")");
    continue;
  }
  const input = fs.readFileSync(p, "utf8");
  const t0 = performance.now();
  const res = callRaw(OP_NORMALIZE, { input });
  const ms = performance.now() - t0;
  assert.ok(res.data && res.data.status === "done", name + " failed: " + JSON.stringify(res.errors));
  assert.equal(res.data.spec.openapi, "3.2.1");
  const pathCount = Object.keys(res.data.spec.paths || {}).length;
  console.log(
    "  " +
      name.padEnd(12) +
      " src=" +
      res.data.source_format.padEnd(11) +
      " in=" +
      (input.length / 1024).toFixed(1).padStart(8) +
      " KiB" +
      " paths=" +
      String(pathCount).padStart(4) +
      " elapsed=" +
      ms.toFixed(1).padStart(7) +
      " ms" +
      " mem=" +
      (memory.buffer.byteLength / 1048576).toFixed(1).padStart(5) +
      " MiB"
  );
}
console.log("ALL WASM ABI v2 CHECKS PASSED");
