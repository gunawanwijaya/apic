// @ts-check

import { createApic } from "./apic.js";

/** @type {Awaited<ReturnType<typeof createApic>> | null} */
let apic = null;
let reqSeq = 0;
/** @type {Map<number, { resolve: (v: any) => void, reject: (e: Error) => void }>} */
const pendingResolves = new Map();

/**
 * @param {string} phase
 * @param {number} [loaded]
 * @param {number} [total]
 * @param {string} [note]
 */
function emitProgress(phase, loaded = 0, total = 0, note = "") {
  self.postMessage({ event: "progress", phase, loaded, total, note });
}

/**
 * @param {string[]} refs
 * @param {number} callId
 * @returns {Promise<{ resolved: Record<string, string>, failed: Record<string, string> }>}
 */
function requestHostResolve(refs, callId) {
  const reqId = ++reqSeq;
  return new Promise((resolve, reject) => {
    pendingResolves.set(reqId, { resolve, reject });
    self.postMessage({ event: "resolve", callId, reqId, refs });
  });
}

self.addEventListener("message", async (ev) => {
  const msg = ev.data || {};
  if (msg.event === "resolve.reply") {
    const waiter = pendingResolves.get(msg.reqId);
    if (!waiter) return;
    pendingResolves.delete(msg.reqId);
    if (msg.error) waiter.reject(new Error(String(msg.error)));
    else waiter.resolve({ resolved: msg.resolved || {}, failed: msg.failed || {} });
    return;
  }

  const { id, cmd, payload = {} } = msg;
  /** @param {any} result @param {string | null} [error] */
  const reply = (result, error = null) => self.postMessage({ id, result, error });

  try {
    if (cmd === "init") {
      emitProgress("Loading apic.wasm…", 0, 0, payload.wasmUrl || "apic.wasm");
      const src = payload.wasmBytes ? payload.wasmBytes : fetch(payload.wasmUrl || "./apic.wasm");
      apic = await createApic(src);
      reply({ version: apic.version(), memoryBytes: apic.memoryBytes() });
      return;
    }

    if (!apic) {
      throw new Error("Worker apic.wasm not initialized (send cmd: 'init' first)");
    }

    if (cmd === "version") {
      reply({ version: apic.version(), memoryBytes: apic.memoryBytes() });
      return;
    }

    if (cmd === "normalize") {
      const res = await apic.normalize(payload.input, {
        target: payload.target,
        baseRef: payload.baseRef,
        files: payload.files,
        filter: payload.filter,
        includeWebhooks: payload.includeWebhooks,
        partial: Boolean(payload.partial),
        resolve: payload.hasResolver
          ? async (target) => {
              const out = await requestHostResolve([target], id);
              if (out.failed && Object.hasOwn(out.failed, target)) {
                throw new Error(out.failed[target]);
              }
              return out.resolved[target];
            }
          : undefined,
      });
      reply({
        ...res,
        spec: undefined,
        memoryBytes: apic.memoryBytes(),
      });
      return;
    }

    if (cmd === "diff") {
      const res = apic.diff(payload.base, payload.head);
      reply({ ...res, memoryBytes: apic.memoryBytes() });
      return;
    }

    if (cmd === "clear") {
      const res = apic.clear(payload.session);
      reply({ ...res, memoryBytes: apic.memoryBytes() });
      return;
    }

    throw new Error(`Unknown worker command: ${cmd}`);
  } catch (err) {
    reply(null, err instanceof Error ? err.message : String(err));
  }
});
