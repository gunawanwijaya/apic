// @ts-check

/**
 * @param {{
 *   wasmUrl?: string,
 *   workerUrl?: string,
 *   getPersist?: () => boolean,
 *   onProgress?: (ev: { phase: string, note?: string }) => void,
 * }} [opts]
 */
export function createInspectorClient(opts = {}) {
  const appEl = typeof document !== "undefined" ? document.getElementById("app") : null;
  const pageBase = typeof location !== "undefined" ? location.href : import.meta.url;
  const wasmAttr = appEl?.dataset?.wasmUrl;
  const workerAttr = appEl?.dataset?.workerUrl;
  const wasmUrl =
    opts.wasmUrl ||
    (wasmAttr ? new URL(wasmAttr, pageBase).href : new URL("./apic.wasm", import.meta.url).href);
  const workerUrl =
    opts.workerUrl ||
    (workerAttr
      ? new URL(workerAttr, pageBase).href
      : new URL("./worker.min.js", import.meta.url).href);

  let seq = 0;
  /** @type {Map<number, { resolve: (v: any) => void, reject: (e: Error) => void }>} */
  const pending = new Map();
  /** @type {Worker | null} */
  let worker = null;
  /** @type {Promise<any> | null} */
  let initPromise = null;

  function spawn() {
    const w = new Worker(workerUrl, { type: "module" });
    w.addEventListener("message", (ev) => {
      const data = ev.data || {};
      if (data.event === "progress") {
        opts.onProgress?.({ phase: String(data.phase || ""), note: String(data.note || "") });
        return;
      }
      const waiter = data.id !== undefined ? pending.get(data.id) : undefined;
      if (!waiter) return;
      pending.delete(data.id);
      if (data.error) waiter.reject(new Error(String(data.error)));
      else waiter.resolve(data.result);
    });
    w.addEventListener("error", (ev) => {
      const err = new Error(ev.message || "Inspector worker crashed");
      for (const [, p] of pending) p.reject(err);
      pending.clear();
    });
    return w;
  }

  /**
   * @param {string} cmd
   * @param {Record<string, any>} [payload]
   * @param {Transferable[]} [transfer]
   */
  function call(cmd, payload = {}, transfer = []) {
    if (!worker) worker = spawn();
    const id = ++seq;
    return new Promise((resolve, reject) => {
      pending.set(id, { resolve, reject });
      worker?.postMessage({ id, cmd, payload }, transfer);
    });
  }

  async function ensureInit() {
    if (worker && initPromise) return await initPromise;
    worker = spawn();
    initPromise = call("init", { wasmUrl, persist: Boolean(opts.getPersist?.()) });
    return await initPromise;
  }

  async function recycle() {
    initPromise = null;
    for (const [, p] of pending) p.reject(new Error("Worker recycled"));
    pending.clear();
    if (worker) {
      worker.terminate();
      worker = null;
    }
    return await ensureInit();
  }

  return {
    ensureInit,
    recycle,
    /** @param {string} cmd @param {Record<string, any>} [payload] @param {Transferable[]} [transfer] */
    async send(cmd, payload = {}, transfer = []) {
      await ensureInit();
      return await call(cmd, payload, transfer);
    },
    /** @param {ArrayBuffer} buffer */
    async addZip(buffer) {
      await ensureInit();
      return await call("addZip", { bytes: buffer }, [buffer]);
    },
  };
}
