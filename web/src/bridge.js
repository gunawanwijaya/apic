// @ts-check

import { parseJSONPreservingBigInts } from "./apic.js";

/**
 * Shape-mirrored Worker bridge for apic.wasm with reverse-RPC resolution
 * and manual linear-memory reclamation via recycle().
 * @param {{
 *   wasmUrl?: string,
 *   wasmBytes?: BufferSource | ArrayBuffer,
 *   workerUrl?: URL | string,
 *   maxMemoryBytes?: number,
 *   onProgress?: (ev: { phase?: string, loaded?: number, total?: number, note?: string }) => void,
 * }} [opts]
 */
export function createApicWorkerBridge(opts = {}) {
  const defaultWorkerUrl = new URL("./worker.js", import.meta.url);
  const workerUrl = opts.workerUrl ? new URL(opts.workerUrl, import.meta.url) : defaultWorkerUrl;
  const maxMemoryBytes = opts.maxMemoryBytes ?? 0;

  let seq = 0;
  /** @type {Map<number, { resolve: (v: any) => void, reject: (e: Error) => void }>} */
  const pending = new Map();
  /** @type {Map<number, (target: string) => Promise<string | Uint8Array> | string | Uint8Array>} */
  const resolvers = new Map();
  /** @type {Worker | null} */
  let worker = null;
  /** @type {Promise<any> | null} */
  let initPromise = null;
  let lastMemoryBytes = 0;

  function spawnWorker() {
    const w = new Worker(workerUrl, { type: "module" });
    w.addEventListener("message", async (ev) => {
      const data = ev.data || {};
      if (data.event === "progress") {
        opts.onProgress?.(data);
        return;
      }
      if (data.event === "resolve") {
        const { callId, reqId, refs = [] } = data;
        /** @type {Record<string, string>} */
        const resolved = {};
        /** @type {Record<string, string>} */
        const failed = {};
        const resolver = callId !== undefined ? resolvers.get(callId) || null : null;
        for (const ref of refs) {
          if (!resolver) {
            failed[ref] = "no resolver configured";
            continue;
          }
          try {
            const val = await resolver(ref);
            resolved[ref] = val instanceof Uint8Array ? new TextDecoder().decode(val) : String(val);
          } catch (err) {
            failed[ref] = err instanceof Error ? err.message : String(err);
          }
        }
        if (w !== worker) return;
        w.postMessage({ event: "resolve.reply", reqId, resolved, failed });
        return;
      }
      const { id, result, error } = data;
      const p = id !== undefined ? pending.get(id) : undefined;
      if (!p) return;
      pending.delete(id);
      resolvers.delete(id);
      if (error) p.reject(new Error(String(error)));
      else p.resolve(result);
    });
    w.addEventListener("error", (ev) => {
      if (w !== worker) return;
      const err = new Error(ev.message || "apic worker error");
      for (const [, p] of pending) p.reject(err);
      pending.clear();
      resolvers.clear();
    });
    return w;
  }

  /**
   * @param {string} cmd
   * @param {Record<string, any>} [payload]
   * @param {((target: string) => Promise<string | Uint8Array> | string | Uint8Array)} [resolver]
   */
  function rpc(cmd, payload = {}, resolver = undefined) {
    if (!worker) worker = spawnWorker();
    const id = ++seq;
    if (resolver) resolvers.set(id, resolver);
    return new Promise((resolve, reject) => {
      pending.set(id, { resolve, reject });
      try {
        worker?.postMessage({ id, cmd, payload });
      } catch (err) {
        pending.delete(id);
        resolvers.delete(id);
        reject(err instanceof Error ? err : new Error(String(err)));
      }
    });
  }

  async function ensureInit() {
    if (worker && initPromise) return await initPromise;
    worker = spawnWorker();
    const initPayload = {
      wasmUrl: opts.wasmUrl || new URL("../apic.wasm", import.meta.url).href,
      wasmBytes: opts.wasmBytes,
    };
    initPromise = rpc("init", initPayload);
    const info = await initPromise;
    lastMemoryBytes = info?.memoryBytes || 0;
    return info;
  }

  async function recycle() {
    initPromise = null;
    lastMemoryBytes = 0;
    for (const [, p] of pending) p.reject(new Error("worker recycled"));
    pending.clear();
    resolvers.clear();
    if (worker) {
      worker.terminate();
      worker = null;
    }
    await ensureInit();
  }

  function terminate() {
    initPromise = null;
    lastMemoryBytes = 0;
    for (const [, p] of pending) p.reject(new Error("worker terminated"));
    pending.clear();
    resolvers.clear();
    if (worker) {
      worker.terminate();
      worker = null;
    }
  }

  return {
    ensureInit,
    recycle,
    terminate,
    memoryBytes() {
      return lastMemoryBytes;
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
     * }} [optsCall]
     */
    async normalize(input, optsCall = {}) {
      await ensureInit();
      const res = await rpc(
        "normalize",
        {
          input,
          target: optsCall.target,
          baseRef: optsCall.baseRef,
          files: optsCall.files,
          filter: optsCall.filter,
          includeWebhooks: optsCall.includeWebhooks,
          partial: Boolean(optsCall.partial),
          hasResolver: Boolean(optsCall.resolve),
        },
        optsCall.resolve,
      );
      lastMemoryBytes = res?.memoryBytes || lastMemoryBytes;
      const specText = res?.specText || "";
      const out = {
        ...res,
        spec: specText ? parseJSONPreservingBigInts(specText) : undefined,
      };
      if (maxMemoryBytes > 0 && lastMemoryBytes > maxMemoryBytes) {
        await recycle();
      }
      return out;
    },
    /**
     * @param {string} base
     * @param {string} head
     */
    async diff(base, head) {
      await ensureInit();
      const res = await rpc("diff", { base, head });
      lastMemoryBytes = res?.memoryBytes || lastMemoryBytes;
      return res;
    },
    /**
     * @param {string} [session]
     */
    async clear(session) {
      await ensureInit();
      return await rpc("clear", session ? { session } : {});
    },
  };
}
