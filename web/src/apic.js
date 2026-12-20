// @ts-check

export const ABI_VERSION = 2;

export const OP_ABI_VERSION = 0;
export const OP_NORMALIZE = 1;
export const OP_RESUME = 2;
export const OP_DIFF = 3;
export const OP_CLEAR = 4;

const encoder = new TextEncoder();
const decoder = new TextDecoder();

/**
 * Parse JSON while preserving integer literals outside JS safe-integer range
 * via Baseline 2025 JSON.rawJSON when available.
 * @param {string} text
 * @returns {any}
 */
export function parseJSONPreservingBigInts(text) {
  const jsonExt = /** @type {JSON & { rawJSON?: (raw: string) => unknown }} */ (JSON);
  const rawJSON = jsonExt.rawJSON;
  if (typeof rawJSON === "function") {
    const parseExt =
      /** @type {(text: string, reviver?: (key: string, value: any, ctx?: { source?: string }) => any) => any} */ (
        JSON.parse
      );
    return parseExt(text, (_key, value, ctx) => {
      if (
        typeof value === "number" &&
        ctx &&
        typeof ctx.source === "string" &&
        !Number.isSafeInteger(value) &&
        /^-?\d+$/.test(ctx.source)
      ) {
        return rawJSON.call(JSON, ctx.source);
      }
      return value;
    });
  }
  return JSON.parse(text);
}

/**
 * Minimal WASI preview1 shim for apic.wasm (17 imports, no filesystem access).
 * @param {() => WebAssembly.Memory | null} getMemory
 */
export function createWasiShim(getMemory) {
  const EBADF = 8;
  const ENOSYS = 52;

  const base = {
    /** @param {number} argcPtr @param {number} argvBufSizePtr */
    args_sizes_get(argcPtr, argvBufSizePtr) {
      const dv = new DataView(/** @type {WebAssembly.Memory} */ (getMemory()).buffer);
      dv.setUint32(argcPtr, 0, true);
      dv.setUint32(argvBufSizePtr, 0, true);
      return 0;
    },
    args_get() {
      return 0;
    },
    /** @param {number} countPtr @param {number} bufSizePtr */
    environ_sizes_get(countPtr, bufSizePtr) {
      const dv = new DataView(/** @type {WebAssembly.Memory} */ (getMemory()).buffer);
      dv.setUint32(countPtr, 0, true);
      dv.setUint32(bufSizePtr, 0, true);
      return 0;
    },
    environ_get() {
      return 0;
    },
    /** @param {number} id @param {bigint} _precision @param {number} outPtr */
    clock_time_get(id, _precision, outPtr) {
      const dv = new DataView(/** @type {WebAssembly.Memory} */ (getMemory()).buffer);
      const ns =
        id === 0 ? BigInt(Date.now()) * 1000000n : BigInt(Math.round(performance.now() * 1e6));
      dv.setBigUint64(outPtr, ns, true);
      return 0;
    },
    /** @param {number} ptr @param {number} len */
    random_get(ptr, len) {
      const buf = new Uint8Array(/** @type {WebAssembly.Memory} */ (getMemory()).buffer, ptr, len);
      globalThis.crypto.getRandomValues(buf);
      return 0;
    },
    /** @param {number} fd @param {number} iovsPtr @param {number} iovsLen @param {number} nwrittenPtr */
    fd_write(fd, iovsPtr, iovsLen, nwrittenPtr) {
      const dv = new DataView(/** @type {WebAssembly.Memory} */ (getMemory()).buffer);
      const mem = new Uint8Array(/** @type {WebAssembly.Memory} */ (getMemory()).buffer);
      let written = 0;
      for (let i = 0; i < iovsLen; i++) {
        const ptr = dv.getUint32(iovsPtr + i * 8, true);
        const len = dv.getUint32(iovsPtr + i * 8 + 4, true);
        if (fd === 2) {
          const proc = /** @type {any} */ (globalThis).process;
          proc?.stderr?.write?.(decoder.decode(mem.subarray(ptr, ptr + len)));
        }
        written += len;
      }
      dv.setUint32(nwrittenPtr, written, true);
      return 0;
    },
    /** @param {number} _fd @param {number} _iovsPtr @param {number} _iovsLen @param {number} nreadPtr */
    fd_read(_fd, _iovsPtr, _iovsLen, nreadPtr) {
      const dv = new DataView(/** @type {WebAssembly.Memory} */ (getMemory()).buffer);
      dv.setUint32(nreadPtr, 0, true);
      return 0;
    },
    fd_close() {
      return 0;
    },
    /** @param {number} fd @param {number} statPtr */
    fd_fdstat_get(fd, statPtr) {
      if (fd > 2) return EBADF;
      const dv = new DataView(/** @type {WebAssembly.Memory} */ (getMemory()).buffer);
      dv.setUint8(statPtr, 2);
      return 0;
    },
    fd_fdstat_set_flags() {
      return 0;
    },
    fd_prestat_get() {
      return EBADF;
    },
    fd_prestat_dir_name() {
      return EBADF;
    },
    sched_yield() {
      return 0;
    },
    /** @param {number} inPtr @param {number} outPtr @param {number} nsubs @param {number} neventsPtr */
    poll_oneoff(inPtr, outPtr, nsubs, neventsPtr) {
      const dv = new DataView(/** @type {WebAssembly.Memory} */ (getMemory()).buffer);
      for (let i = 0; i < nsubs; i++) {
        const userdata = dv.getBigUint64(inPtr + i * 48, true);
        const tag = dv.getUint8(inPtr + i * 48 + 8);
        dv.setBigUint64(outPtr + i * 32, userdata, true);
        dv.setUint16(outPtr + i * 32 + 8, 0, true);
        dv.setUint8(outPtr + i * 32 + 10, tag);
      }
      dv.setUint32(neventsPtr, nsubs, true);
      return 0;
    },
    /** @param {number} code */
    proc_exit(code) {
      throw new Error(`wasi proc_exit(${code})`);
    },
  };

  return new Proxy(base, {
    get(target, prop) {
      if (prop in target) return /** @type {any} */ (target)[prop];
      return () => ENOSYS;
    },
  });
}

/**
 * Instantiate an apic.wasm source (BufferSource, WebAssembly.Module, Response, or Promise<Response>).
 * @param {BufferSource | WebAssembly.Module | Response | Promise<Response>} source
 */
export async function createApic(source) {
  const resolvedSource = await source;
  /** @type {WebAssembly.Memory | null} */
  let memory = null;
  const imports = {
    wasi_snapshot_preview1: createWasiShim(() => memory),
  };

  /** @type {WebAssembly.Instance} */
  let instance;
  if (resolvedSource instanceof WebAssembly.Instance) {
    instance = resolvedSource;
  } else if (resolvedSource instanceof WebAssembly.Module) {
    instance = await WebAssembly.instantiate(resolvedSource, imports);
  } else if (typeof Response !== "undefined" && resolvedSource instanceof Response) {
    if (typeof WebAssembly.instantiateStreaming === "function") {
      const fallback =
        !resolvedSource.bodyUsed && typeof resolvedSource.clone === "function"
          ? resolvedSource.clone()
          : resolvedSource;
      try {
        const streamed = await WebAssembly.instantiateStreaming(resolvedSource, imports);
        instance = streamed.instance;
      } catch {
        const bytes = await fallback.arrayBuffer();
        const compiled = await WebAssembly.compile(bytes);
        instance = await WebAssembly.instantiate(compiled, imports);
      }
    } else {
      const bytes = await resolvedSource.arrayBuffer();
      const compiled = await WebAssembly.compile(bytes);
      instance = await WebAssembly.instantiate(compiled, imports);
    }
  } else {
    const compiled = await WebAssembly.compile(/** @type {BufferSource} */ (resolvedSource));
    instance = await WebAssembly.instantiate(compiled, imports);
  }

  const exports = /** @type {any} */ (instance.exports);
  memory = exports.memory;
  if (typeof exports._initialize === "function") {
    exports._initialize();
  }

  /**
   * Call a raw ABI v2 opcode and return the parsed envelope + raw UTF-8 output text.
   * @param {number} opcode
   * @param {unknown} payload
   */
  function callRaw(opcode, payload) {
    const inputBytes = encoder.encode(JSON.stringify(payload ?? {}));
    const inPtr = exports.alloc(inputBytes.length);
    new Uint8Array(/** @type {WebAssembly.Memory} */ (memory).buffer, inPtr, inputBytes.length).set(
      inputBytes,
    );

    let packed;
    try {
      packed = BigInt.asUintN(64, BigInt(exports.apic_call(opcode, inPtr, inputBytes.length)));
    } finally {
      exports.dealloc(inPtr, inputBytes.length);
    }

    const outPtr = Number((packed >> 32n) & 0xffffffffn);
    const outLen = Number(packed & 0xffffffffn);
    let outBytes;
    try {
      outBytes = new Uint8Array(
        /** @type {WebAssembly.Memory} */ (memory).buffer,
        outPtr,
        outLen,
      ).slice();
    } finally {
      exports.dealloc(outPtr, outLen);
    }

    const rawText = decoder.decode(outBytes);
    const envelope = parseJSONPreservingBigInts(rawText);
    return { envelope, rawText };
  }

  /**
   * @param {number} opcode
   * @param {unknown} payload
   */
  function call(opcode, payload) {
    const { envelope } = callRaw(opcode, payload);
    if (Array.isArray(envelope.errors) && envelope.errors.length > 0) {
      const first = envelope.errors[0];
      const err = new Error(first.message || "apic ABI error");
      /** @type {any} */ (err).code = first.code;
      /** @type {any} */ (err).errors = envelope.errors;
      throw err;
    }
    return envelope.data;
  }

  return {
    memoryBytes() {
      return memory ? memory.buffer.byteLength : 0;
    },
    callRaw,
    version() {
      return call(OP_ABI_VERSION, {});
    },
    /**
     * @param {string} input
     * @param {{
     *   target?: string,
     *   baseRef?: string,
     *   files?: Record<string, string>,
     *   filter?: string[],
     *   includeWebhooks?: boolean,
     *   partial?: boolean,
     *   resolve?: (target: string) => Promise<string | Uint8Array> | string | Uint8Array,
     * }} [opts]
     */
    async normalize(input, opts = {}) {
      const payload = {
        input,
        target: opts.target,
        base_ref: opts.baseRef,
        files: opts.files,
        filter: opts.filter,
        include_webhooks: opts.includeWebhooks,
        partial: Boolean(opts.partial),
      };

      let { rawText, envelope } = callRaw(OP_NORMALIZE, payload);
      if (Array.isArray(envelope.errors) && envelope.errors.length > 0) {
        const first = envelope.errors[0];
        const err = new Error(first.message || "normalize failed");
        /** @type {any} */ (err).code = first.code;
        throw err;
      }

      let data = envelope.data;
      while (data && data.status === "need") {
        /** @type {Record<string, string>} */
        const resolved = {};
        /** @type {Record<string, string>} */
        const failed = {};

        for (const ref of data.refs || []) {
          if (!opts.resolve) {
            failed[ref] = "no resolver configured";
            continue;
          }
          try {
            const val = await opts.resolve(ref);
            resolved[ref] = val instanceof Uint8Array ? decoder.decode(val) : String(val);
          } catch (e) {
            failed[ref] = e instanceof Error ? e.message : String(e);
          }
        }

        const resumed = callRaw(OP_RESUME, {
          session: data.session,
          resolved,
          failed,
        });
        rawText = resumed.rawText;
        envelope = resumed.envelope;
        if (Array.isArray(envelope.errors) && envelope.errors.length > 0) {
          const first = envelope.errors[0];
          const err = new Error(first.message || "resume failed");
          /** @type {any} */ (err).code = first.code;
          throw err;
        }
        data = envelope.data;
      }

      // Extract canonical specText without going through JS Number rounding.
      const specText = extractSpecJSONText(rawText);
      return {
        ...data,
        specText,
        spec: specText ? parseJSONPreservingBigInts(specText) : data?.spec,
      };
    },
    /**
     * @param {string} base
     * @param {string} head
     */
    diff(base, head) {
      return call(OP_DIFF, { base, head });
    },
    /**
     * @param {string} [session]
     */
    clear(session) {
      return call(OP_CLEAR, session ? { session } : {});
    },
  };
}

/**
 * Extract the exact `"spec":{...}` slice from a `done` ABI envelope string.
 * @param {string} rawEnvelope
 * @returns {string}
 */
function extractSpecJSONText(rawEnvelope) {
  const marker = '"spec":';
  const idx = rawEnvelope.indexOf(marker);
  if (idx === -1) return "";
  let i = idx + marker.length;
  while (i < rawEnvelope.length && /\s/.test(rawEnvelope[i])) i++;
  if (rawEnvelope[i] !== "{") return "";

  let depth = 0;
  let inStr = false;
  let escaped = false;
  const start = i;
  for (; i < rawEnvelope.length; i++) {
    const ch = rawEnvelope[i];
    if (inStr) {
      if (escaped) escaped = false;
      else if (ch === "\\") escaped = true;
      else if (ch === '"') inStr = false;
      continue;
    }
    if (ch === '"') inStr = true;
    else if (ch === "{") depth++;
    else if (ch === "}") {
      depth--;
      if (depth === 0) return rawEnvelope.slice(start, i + 1);
    }
  }
  return "";
}
