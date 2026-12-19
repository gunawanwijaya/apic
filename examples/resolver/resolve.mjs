import fs from "node:fs";
import path from "node:path";

const OP_NORMALIZE = 1;
const OP_RESUME = 2;

const specPath = process.argv[2];
if (!specPath) {
  console.error("usage: node examples/resolver/resolve.mjs <spec-path>");
  process.exit(2);
}

const wasmPath = path.resolve(process.env.APIC_WASM_PATH ?? ".cache/exert/bin/apic.wasm");
const rootDir = fs.realpathSync(path.resolve(process.env.RESOLVER_ROOT ?? "."));
const baseSub = process.env.RESOLVER_BASE ?? ".";
const allowHttp = process.env.RESOLVER_ALLOW_HTTP === "1";

const encoder = new TextEncoder();
const decoder = new TextDecoder();

function createWasiShim(getMemory) {
  const EBADF = 8;
  const ENOSYS = 52;
  const base = {
    args_sizes_get(a, b) {
      const dv = new DataView(getMemory().buffer);
      dv.setUint32(a, 0, true);
      dv.setUint32(b, 0, true);
      return 0;
    },
    args_get() { return 0; },
    environ_sizes_get(a, b) {
      const dv = new DataView(getMemory().buffer);
      dv.setUint32(a, 0, true);
      dv.setUint32(b, 0, true);
      return 0;
    },
    environ_get() { return 0; },
    clock_time_get(id, _p, outPtr) {
      const dv = new DataView(getMemory().buffer);
      const ns = id === 0 ? BigInt(Date.now()) * 1000000n : BigInt(Math.round(performance.now() * 1e6));
      dv.setBigUint64(outPtr, ns, true);
      return 0;
    },
    random_get(p, n) {
      globalThis.crypto.getRandomValues(new Uint8Array(getMemory().buffer, p, n));
      return 0;
    },
    fd_write(fd, iovsPtr, iovsLen, nwrittenPtr) {
      const dv = new DataView(getMemory().buffer);
      const mem = new Uint8Array(getMemory().buffer);
      let written = 0;
      for (let i = 0; i < iovsLen; i++) {
        const ptr = dv.getUint32(iovsPtr + i * 8, true);
        const len = dv.getUint32(iovsPtr + i * 8 + 4, true);
        if (fd === 2) process.stderr.write(decoder.decode(mem.subarray(ptr, ptr + len)));
        written += len;
      }
      dv.setUint32(nwrittenPtr, written, true);
      return 0;
    },
    fd_fdstat_get(fd, statPtr) {
      if (fd > 2) return EBADF;
      const dv = new DataView(getMemory().buffer);
      dv.setUint8(statPtr, 2);
      return 0;
    },
    fd_prestat_get() { return EBADF; },
    fd_prestat_dir_name() { return EBADF; },
    fd_close() { return 0; },
    sched_yield() { return 0; },
    poll_oneoff(inPtr, outPtr, nsubs, neventsPtr) {
      const dv = new DataView(getMemory().buffer);
      for (let i = 0; i < nsubs; i++) {
        dv.setBigUint64(outPtr + i * 32, dv.getBigUint64(inPtr + i * 48, true), true);
        dv.setUint16(outPtr + i * 32 + 8, 0, true);
        dv.setUint8(outPtr + i * 32 + 10, dv.getUint8(inPtr + i * 48 + 8));
      }
      dv.setUint32(neventsPtr, nsubs, true);
      return 0;
    },
    proc_exit(code) { throw new Error("wasi proc_exit(" + code + ")"); },
  };
  return new Proxy(base, { get(t, k) { return k in t ? t[k] : () => ENOSYS; } });
}

async function resolveTarget(target) {
  if (target.startsWith("http://") || target.startsWith("https://")) {
    if (!allowHttp) throw new Error("remote ref '" + target + "' denied (set RESOLVER_ALLOW_HTTP=1)");
    const headers = {};
    if (process.env.BEARER_TOKEN) headers.Authorization = "Bearer " + process.env.BEARER_TOKEN;
    else if (process.env.BASIC_AUTH) headers.Authorization = "Basic " + Buffer.from(process.env.BASIC_AUTH).toString("base64");
    const resp = await fetch(target, { headers });
    if (!resp.ok) throw new Error("HTTP " + resp.status + " for " + target);
    return await resp.text();
  }
  if (target.includes("://")) throw new Error("unsupported URI scheme in ref '" + target + "'");
  if (path.isAbsolute(target) || target.includes("\\")) throw new Error("absolute path ref '" + target + "' is forbidden");
  const candidate = fs.realpathSync(path.resolve(rootDir, baseSub, target));
  const rel = path.relative(rootDir, candidate);
  if (rel === "" || rel.startsWith("..") || path.isAbsolute(rel)) {
    throw new Error("ref '" + target + "' escapes RESOLVER_ROOT");
  }
  return fs.readFileSync(candidate, "utf8");
}

const mod = await WebAssembly.compile(fs.readFileSync(wasmPath));
let memory = null;
const inst = await WebAssembly.instantiate(mod, { wasi_snapshot_preview1: createWasiShim(() => memory) });
memory = inst.exports.memory;
if (typeof inst.exports._initialize === "function") inst.exports._initialize();
const { alloc, dealloc, apic_call } = inst.exports;

function call(opcode, payload) {
  const raw = encoder.encode(JSON.stringify(payload));
  const inPtr = alloc(raw.length);
  new Uint8Array(memory.buffer, inPtr, raw.length).set(raw);
  let packed;
  try {
    packed = BigInt.asUintN(64, BigInt(apic_call(opcode, inPtr, raw.length)));
  } finally {
    dealloc(inPtr, raw.length);
  }
  const outPtr = Number((packed >> 32n) & 0xffffffffn);
  const outLen = Number(packed & 0xffffffffn);
  let outBytes;
  try {
    outBytes = new Uint8Array(memory.buffer, outPtr, outLen).slice();
  } finally {
    dealloc(outPtr, outLen);
  }
  const text = decoder.decode(outBytes);
  if (typeof JSON.rawJSON === "function") {
    return JSON.parse(text, (_k, v, ctx) => {
      if (typeof v === "number" && ctx && typeof ctx.source === "string" && !Number.isSafeInteger(v) && /^-?\d+$/.test(ctx.source)) {
        return JSON.rawJSON(ctx.source);
      }
      return v;
    });
  }
  return JSON.parse(text);
}

let res = call(OP_NORMALIZE, { input: fs.readFileSync(specPath, "utf8") });
while (res.data && res.data.status === "need") {
  const resolved = {};
  const failed = {};
  for (const ref of res.data.refs) {
    try {
      resolved[ref] = await resolveTarget(ref);
    } catch (err) {
      failed[ref] = err.message;
    }
  }
  res = call(OP_RESUME, { session: res.data.session, resolved, failed });
}
if (res.errors) {
  console.error(JSON.stringify(res.errors));
  process.exit(1);
}
process.stdout.write(JSON.stringify(res.data.spec, null, 2) + "\n");
