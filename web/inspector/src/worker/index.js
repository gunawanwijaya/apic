// @ts-check

import { createApic } from "../../../src/apic.js";
import { createFetchResolver } from "../../../src/resolvers.js";
import { buildArena } from "./arena.js";
import { formatApicCLI, formatWireSnippets } from "./snippets.js";
import { validateOperationRequest } from "./validate.js";
import { createVirtualFS } from "./vfs.js";
import { unpackZip } from "./zip.js";

/**
 * @param {any} graph
 * @param {ReturnType<typeof createVirtualFS>} vfs
 */
function buildSuggestions(graph, vfs) {
  /** @type {Record<string, string[]>} */
  const out = {};
  for (const m of graph?.missing || []) {
    out[m] = vfs.suggestCandidates(m);
  }
  return out;
}

/**
 * Pure Worker-side controller for apic Inspector (runs in Web Worker or Node tests).
 * @param {{
 *   wasmSource: BufferSource | WebAssembly.Module | Response | Promise<Response>,
 *   storage?: import("./vfs.js").StorageAdapter | null,
 *   persist?: boolean,
 *   fetchFn?: typeof fetch,
 *   onProgress?: (ev: { phase: string, note?: string }) => void,
 * }} opts
 */
export function createInspectorEngine(opts) {
  const vfs = createVirtualFS({ storage: opts.storage ?? null, persist: Boolean(opts.persist) });
  /** @type {Awaited<ReturnType<typeof createApic>> | null} */
  let apic = null;
  /** @type {ReturnType<typeof buildArena> | null} */
  let arena = null;
  let activeEntry = "";
  let activeSpecText = "";
  /** @type {"strict" | "partial"} */
  let activeMode = "strict";
  let activeTarget = "3.2";
  /** @type {any} */
  let activeGraph = null;

  async function ensureApic() {
    if (!apic) {
      opts.onProgress?.({ phase: "Loading apic.wasm…" });
      apic = await createApic(opts.wasmSource);
    }
    return apic;
  }

  /**
   * Compile entryPath from the Worker virtual FS.
   * In strict mode, refuses to expose pruned specText if refs are missing,
   * while running a diagnostic partial pass strictly to collect ALL missing refs
   * and the failure-only DAG in one shot.
   * @param {string} entryPath
   * @param {{ target?: string, mode?: "strict" | "partial", filter?: string[], includeWebhooks?: boolean }} [cfg]
   */
  async function compileEntry(entryPath, cfg = {}) {
    const inst = await ensureApic();
    const target = cfg.target || activeTarget;
    const mode = cfg.mode || activeMode;
    activeEntry = entryPath;
    activeTarget = target;
    activeMode = mode;

    const input = vfs.readText(entryPath);
    const resolve = (/** @type {string} */ ref) => vfs.resolveText(ref, entryPath);

    opts.onProgress?.({ phase: "Normalizing via apic.wasm…", note: entryPath });
    const t0 = performance.now();

    if (mode === "strict") {
      try {
        const res = await inst.normalize(input, {
          target,
          baseRef: entryPath,
          filter: cfg.filter,
          includeWebhooks: cfg.includeWebhooks,
          partial: false,
          resolve,
        });
        activeSpecText = res.specText;
        activeGraph = null;
        arena = buildArena(activeSpecText);
        return {
          status: "ok",
          mode,
          entryPath,
          target: res.target,
          sourceFormat: res.source_format,
          parseMs: Math.round((performance.now() - t0) * 10) / 10,
          partial: false,
          missing: /** @type {string[]} */ ([]),
          graph: null,
          suggestions: /** @type {Record<string, string[]>} */ ({}),
          summary: {
            protocol: arena.protocol,
            info: arena.info,
            counts: arena.counts,
          },
          specText: activeSpecText,
          cli: formatApicCLI({
            entryPath,
            target,
            partial: false,
            hasExternalRefs: vfs.list().length > 1,
          }),
          memoryBytes: inst.memoryBytes(),
        };
      } catch (strictErr) {
        // Gather full missing set + failure-only DAG without leaking pruned output as strict success.
        const diag = await inst
          .normalize(input, {
            target,
            baseRef: entryPath,
            filter: cfg.filter,
            includeWebhooks: cfg.includeWebhooks,
            partial: true,
            resolve,
          })
          .catch(() => null);
        if (diag?.graph && Array.isArray(diag.graph.missing) && diag.graph.missing.length > 0) {
          arena = null;
          activeSpecText = "";
          activeGraph = diag.graph;
          return {
            status: "missing",
            mode,
            entryPath,
            error: strictErr instanceof Error ? strictErr.message : String(strictErr),
            partial: false,
            missing: diag.graph.missing,
            graph: diag.graph,
            suggestions: buildSuggestions(diag.graph, vfs),
            summary: null,
            specText: "",
            cli: formatApicCLI({ entryPath, target, partial: true, hasExternalRefs: true }),
            memoryBytes: inst.memoryBytes(),
          };
        }
        arena = null;
        activeSpecText = "";
        activeGraph = null;
        throw strictErr;
      }
    }

    const res = await inst.normalize(input, {
      target,
      baseRef: entryPath,
      filter: cfg.filter,
      includeWebhooks: cfg.includeWebhooks,
      partial: true,
      resolve,
    });
    activeSpecText = res.specText;
    activeGraph = res.graph || null;
    arena = buildArena(activeSpecText);
    const missing = activeGraph?.missing || [];
    return {
      status: missing.length > 0 ? "partial" : "ok",
      mode,
      entryPath,
      target: res.target,
      sourceFormat: res.source_format,
      parseMs: Math.round((performance.now() - t0) * 10) / 10,
      partial: missing.length > 0,
      missing,
      graph: activeGraph,
      suggestions: buildSuggestions(activeGraph, vfs),
      summary: {
        protocol: arena.protocol,
        info: arena.info,
        counts: arena.counts,
      },
      specText: activeSpecText,
      cli: formatApicCLI({
        entryPath,
        target,
        partial: missing.length > 0,
        hasExternalRefs: vfs.list().length > 1,
      }),
      memoryBytes: inst.memoryBytes(),
    };
  }

  return {
    vfs,
    async init() {
      const inst = await ensureApic();
      const restored = await vfs.hydrateFromStorage();
      return { version: inst.version(), restoredFiles: restored, memoryBytes: inst.memoryBytes() };
    },
    getState() {
      return {
        entryPath: activeEntry,
        mode: activeMode,
        target: activeTarget,
        files: vfs.list(),
        aliases: vfs.getAliases(),
        skipped: vfs.getSkipped(),
        hasArena: Boolean(arena),
        graph: activeGraph,
        memoryBytes: apic ? apic.memoryBytes() : 0,
      };
    },
    /** @param {Array<{ path: string, content: string | Uint8Array }>} entries */
    async addFiles(entries) {
      const added = await vfs.putMany(entries);
      return { added, files: vfs.list() };
    },
    /** @param {ArrayBuffer | Uint8Array} zipBytes */
    async addZip(zipBytes) {
      opts.onProgress?.({ phase: "Extracting ZIP archive…" });
      const entries = await unpackZip(zipBytes);
      const added = await vfs.putMany(entries.map((e) => ({ path: e.path, content: e.bytes })));
      return { added, files: vfs.list() };
    },
    /**
     * @param {string} filename
     * @param {string} text
     * @param {{ target?: string, mode?: "strict" | "partial" }} [cfg]
     */
    async loadText(filename, text, cfg = {}) {
      const norm = await vfs.put(filename || "spec.yaml", text);
      return await compileEntry(norm, cfg);
    },
    /**
     * @param {string} url
     * @param {{ allowHttp?: boolean, proxyUrl?: string, headers?: Record<string, string>, target?: string, mode?: "strict" | "partial" }} [cfg]
     */
    async loadUrl(url, cfg = {}) {
      const fetcher = createFetchResolver({
        allowHttp: cfg.allowHttp,
        proxyUrl: cfg.proxyUrl,
        headers: cfg.headers,
        fetchFn: opts.fetchFn,
      });
      const text = await fetcher(url);
      const name = new URL(url).pathname.split("/").pop() || "remote.yaml";
      const val = typeof text === "string" ? text : new TextDecoder().decode(text);
      return await this.loadText(name, val, { target: cfg.target, mode: cfg.mode });
    },
    loadEntry: compileEntry,
    /** @param {string} missingRef @param {string} targetKey */
    async mapAliasAndReload(missingRef, targetKey) {
      vfs.setAlias(missingRef, targetKey);
      return activeEntry ? await compileEntry(activeEntry) : null;
    },
    /** @param {string} missingRef @param {string} text */
    async pasteInlineAndReload(missingRef, text) {
      await vfs.putInline(missingRef, text);
      return activeEntry ? await compileEntry(activeEntry) : null;
    },
    /** @param {string} ref */
    async skipAndPartial(ref) {
      if (ref) vfs.skipRef(ref);
      return activeEntry ? await compileEntry(activeEntry, { mode: "partial" }) : null;
    },
    /** @param {{ group?: string, query?: string, offset?: number, limit?: number }} [q] */
    queryExplorer(q = {}) {
      if (!arena) return { total: 0, offset: 0, rows: [] };
      return arena.queryRows(q);
    },
    /** @param {string} refKind @param {number} refIdx */
    inspect(refKind, refIdx) {
      if (!arena) throw new Error("No normalized spec loaded");
      return arena.inspect(refKind, refIdx);
    },
    /**
     * @param {{
     *   direction?: "operation" | "webhook",
     *   opIdx: number,
     *   contentType?: string,
     *   bodyText?: string,
     *   params?: Record<string, string>,
     *   authValue?: string,
     *   authHeader?: { name: string, value: string } | null,
     *   authQuery?: { name: string, value: string } | null,
     *   serverUrl?: string,
     * }} req
     */
    evaluateComposer(req) {
      if (!arena) throw new Error("No normalized spec loaded");
      const list = req.direction === "webhook" ? arena.webhooks : arena.operations;
      const op = list[req.opIdx];
      if (!op) throw new Error("Operation not found");
      const validation = validateOperationRequest(arena, op, {
        contentType: req.contentType,
        bodyText: req.bodyText,
        params: req.params,
        authValue: req.authValue,
      });
      const snippets = formatWireSnippets({
        method: op.method,
        serverUrl: req.serverUrl || arena.servers[0]?.url || "https://api.example.test",
        path: op.path,
        parameters: op.parameters,
        paramValues: req.params,
        authHeader: req.authHeader ?? null,
        authQuery: req.authQuery ?? null,
        contentType: req.contentType || op.requestContentType,
        bodyText: req.bodyText,
      });
      return { validation, snippets };
    },
    /** @param {string} baseText @param {string} headText */
    async diff(baseText, headText) {
      const inst = await ensureApic();
      return inst.diff(baseText, headText);
    },
    async clearWorkspace() {
      await vfs.clear();
      arena = null;
      activeEntry = "";
      activeSpecText = "";
      activeGraph = null;
      return { cleared: true, files: vfs.list() };
    },
    async clearOpfs() {
      await vfs.clearStorage();
      return { cleared: true };
    },
  };
}
