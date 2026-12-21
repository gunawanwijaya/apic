// @ts-check

import { createInspectorEngine } from "./worker/index.js";
import { createOPFSStorage } from "./worker/vfs.js";

/** @type {DedicatedWorkerGlobalScope} */
const scope = /** @type {DedicatedWorkerGlobalScope} */ (/** @type {unknown} */ (self));

/** @type {ReturnType<typeof createInspectorEngine> | null} */
let engine = null;

/**
 * @param {string} phase
 * @param {string} [note]
 */
function emitProgress(phase, note = "") {
  scope.postMessage({ event: "progress", phase, note });
}

/** @param {any} res */
function stripSpecText(res) {
  if (!res || typeof res !== "object" || !("specText" in res)) return res;
  const copy = { ...res };
  delete copy.specText;
  return copy;
}

scope.addEventListener("message", async (ev) => {
  const { id, cmd, payload = {} } = ev.data || {};
  /** @param {any} result @param {string | null} [error] */
  const reply = (result, error = null) => scope.postMessage({ id, result, error });

  try {
    if (cmd === "init") {
      const wasmSource = payload.wasmBytes
        ? payload.wasmBytes
        : fetch(payload.wasmUrl || "./apic.wasm");
      engine = createInspectorEngine({
        wasmSource,
        storage: createOPFSStorage(),
        persist: Boolean(payload.persist),
        onProgress: (p) => emitProgress(p.phase, p.note),
      });
      reply(await engine.init());
      return;
    }

    if (!engine) {
      throw new Error("Inspector worker not initialized (send cmd: 'init' first)");
    }

    switch (cmd) {
      case "getState":
        reply(engine.getState());
        return;
      case "addFiles":
        reply(await engine.addFiles(payload.entries || []));
        return;
      case "addZip":
        reply(await engine.addZip(payload.bytes));
        return;
      case "loadText":
        reply(
          stripSpecText(
            await engine.loadText(payload.filename, payload.text, {
              target: payload.target,
              mode: payload.mode,
            }),
          ),
        );
        return;
      case "loadUrl":
        reply(
          stripSpecText(
            await engine.loadUrl(payload.url, {
              allowHttp: Boolean(payload.allowHttp),
              proxyUrl: payload.proxyUrl || "",
              headers: payload.headers || {},
              target: payload.target,
              mode: payload.mode,
            }),
          ),
        );
        return;
      case "loadEntry":
        reply(
          stripSpecText(
            await engine.loadEntry(payload.entryPath, {
              target: payload.target,
              mode: payload.mode,
            }),
          ),
        );
        return;
      case "mapAliasAndReload":
        reply(stripSpecText(await engine.mapAliasAndReload(payload.missingRef, payload.targetKey)));
        return;
      case "pasteInlineAndReload":
        reply(stripSpecText(await engine.pasteInlineAndReload(payload.missingRef, payload.text)));
        return;
      case "skipAndPartial":
        reply(stripSpecText(await engine.skipAndPartial(payload.ref)));
        return;
      case "queryExplorer":
        reply(engine.queryExplorer(payload));
        return;
      case "inspect":
        reply(engine.inspect(payload.refKind, payload.refIdx));
        return;
      case "inspectPointer":
        reply(engine.inspectPointer(payload.pointer));
        return;
      case "evaluateComposer":
        reply(engine.evaluateComposer(payload));
        return;
      case "diff":
        reply(await engine.diff(payload.baseText || "", payload.headText));
        return;
      case "exportSpec":
        reply(await engine.convertExport(payload?.target));
        return;
      case "exportGraph":
        reply(engine.exportGraph());
        return;
      case "setPersist":
        engine.vfs.setPersist(Boolean(payload.enabled));
        reply({ persisted: engine.vfs.isPersisted() });
        return;
      case "clearWorkspace":
        reply(await engine.clearWorkspace());
        return;
      default:
        throw new Error(`Unknown inspector worker command: ${cmd}`);
    }
  } catch (err) {
    reply(null, err instanceof Error ? err.message : String(err));
  }
});
