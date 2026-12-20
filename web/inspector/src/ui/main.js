// @ts-check

import { lay } from "lmnop/layar";
import { lmn } from "lmnop/lmn";
import { batch, effect } from "lmnop/op/signal";
import { createInspectorClient } from "./client.js";
import { DEMO_SPEC_NAME, DEMO_SPEC_TEXT } from "./demo.js";
import { icon } from "./icons.js";
import { mountOptionsDrawer } from "./options.js";
import { mountComposerPane } from "./panes/composer.js";
import { mountContractPane } from "./panes/contract.js";
import { mountExplorerPane } from "./panes/explorer.js";
import { applyDensity, applyTheme, showToast, store } from "./state.js";

applyTheme(store.theme);
applyDensity(store.density);

const client = createInspectorClient({
  onProgress: (p) => {
    store.progress = p.note ? `${p.phase} (${p.note})` : p.phase;
  },
});

let evalSeq = 0;

/** @param {any} res */
async function applyCompileResult(res) {
  if (!res) return;
  batch(() => {
    store.busy = false;
    store.entryPath = res.entryPath || store.entryPath;
    store.status = res.status;
    store.error = res.error || "";
    store.summary = res.summary || null;
    store.specText = res.specText || "";
    store.parseMs = res.parseMs || 0;
    store.sourceFormat = res.sourceFormat || "";
    store.missing = res.missing || [];
    store.graph = res.graph || null;
    store.suggestions = res.suggestions || {};
    store.cli = res.cli || null;
    store.memoryBytes = res.memoryBytes || 0;
    if (res.status === "missing") {
      store.centerView = "dag";
      store.selectedDetail = null;
      store.selectedKey = "";
    } else if (store.centerView === "dag" && store.missing.length === 0) {
      store.centerView = "detail";
    }
  });

  if (res.status === "ok" || res.status === "partial") {
    await refreshExplorer();
    if (!store.selectedKey) {
      const firstOp = store.explorerRows.find(
        (r) => r.refKind === "operation" || r.refKind === "webhook",
      );
      if (firstOp) await selectRow(firstOp);
    }
  } else {
    store.explorerRows = [];
    store.explorerTotal = 0;
  }
}

async function refreshExplorer() {
  const res = await client.send("queryExplorer", {
    group: store.explorerGroup,
    query: store.explorerQuery,
    offset: 0,
    limit: 200,
  });
  store.explorerRows = res.rows || [];
  store.explorerTotal = res.total || 0;
}

/** @param {{ key: string, refKind: string, refIdx: number }} row */
async function selectRow(row) {
  const detail = await client.send("inspect", { refKind: row.refKind, refIdx: row.refIdx });
  batch(() => {
    store.selectedKey = row.key;
    store.centerView = "detail";
    store.selectedDetail = detail;
    if (detail?.data?.responses?.length) {
      store.openOutcome = detail.data.responses[0].status;
    }
    if (detail?.kind === "operation" || detail?.kind === "webhook") {
      store.bodyText = detail.data?.requestSampleText || "";
      store.evaluatedBodyText = "";
      store.paramValues = {};
      store.validation = null;
    }
  });
  if (detail?.kind === "operation" || detail?.kind === "webhook") {
    await evaluateDraft();
  }
}

async function evaluateDraft() {
  const detail = store.selectedDetail;
  if (!detail || (detail.kind !== "operation" && detail.kind !== "webhook")) return;
  const seq = ++evalSeq;
  const draftBody = store.bodyText;
  const authScheme = detail.data?.securitySchemes?.[0];
  const authHeader =
    authScheme && store.authValue.trim()
      ? authScheme.type === "http" && authScheme.scheme === "bearer"
        ? { name: "Authorization", value: `Bearer ${store.authValue.trim()}` }
        : authScheme.in === "header" && authScheme.paramName
          ? { name: authScheme.paramName, value: store.authValue.trim() }
          : null
      : null;

  const out = await client.send("evaluateComposer", {
    direction: detail.kind,
    opIdx: detail.idx,
    contentType: detail.data?.requestContentType || "",
    bodyText: draftBody,
    params: store.paramValues,
    authValue: store.authValue,
    authHeader,
    serverUrl: detail.data?.serverUrl || "",
  });
  if (seq !== evalSeq) return;
  batch(() => {
    store.evaluatedBodyText = draftBody;
    store.validation = out.validation;
    store.snippets = out.snippets;
  });
}

/** @param {FileList} fileList */
async function handleFiles(fileList) {
  store.busy = true;
  store.progress = "Reading uploaded files…";
  try {
    /** @type {Array<{ path: string, content: Uint8Array }>} */
    const rawEntries = [];
    /** @type {string[]} */
    const addedPaths = [];
    let zipCount = 0;
    for (const f of Array.from(fileList)) {
      if (f.name.toLowerCase().endsWith(".zip")) {
        const buf = await f.arrayBuffer();
        const zipRes = await client.addZip(buf);
        addedPaths.push(...(zipRes?.added || []));
        zipCount++;
      } else {
        const rel = /** @type {any} */ (f).webkitRelativePath || f.name;
        const clean = rel.includes("/") ? rel.replace(/^[^/]+\//, "") : rel;
        rawEntries.push({ path: clean, content: new Uint8Array(await f.arrayBuffer()) });
      }
    }
    if (rawEntries.length > 0) {
      const addRes = await client.send("addFiles", { entries: rawEntries });
      addedPaths.push(...(addRes?.added || []));
    }
    const st = await client.send("getState");
    store.files = st.files || [];

    /** @param {string} p */
    const baseName = (p) => p.split("/").pop()?.toLowerCase() || "";
    /** @param {string[]} list */
    const pickEntry = (list) =>
      list.find((p) => /\.(wsdl|ya?ml|json)$/i.test(p)) ||
      list.find((p) => /\.xsd$/i.test(p)) ||
      "";

    const hasPrevEntry = Boolean(
      store.entryPath && store.files.some((f) => f.path === store.entryPath),
    );
    const missingBases = new Set(store.missing.map(baseName));
    const isHealing = Boolean(
      hasPrevEntry &&
        (store.status === "missing" || store.status === "partial") &&
        addedPaths.some((p) => missingBases.has(baseName(p))),
    );

    const entry = isHealing
      ? store.entryPath
      : pickEntry(addedPaths) ||
        (hasPrevEntry ? store.entryPath : "") ||
        pickEntry(store.files.map((f) => f.path));

    if (entry) {
      if (entry !== store.entryPath) {
        store.selectedKey = "";
        store.selectedDetail = null;
      }
      const mode = isHealing && store.status === "partial" ? "partial" : store.mode;
      const res = await client.send("loadEntry", { entryPath: entry, target: store.target, mode });
      await applyCompileResult(res);
      showToast(
        zipCount ? `Unpacked ${zipCount} zip(s) and loaded ${entry}` : `Loaded ${entry}`,
        "ok",
      );
    } else {
      store.busy = false;
      showToast("No WSDL/XSD/OpenAPI entry file found", "err");
    }
  } catch (err) {
    store.busy = false;
    showToast(err instanceof Error ? err.message : String(err), "err");
  }
}

async function loadDemo() {
  store.busy = true;
  try {
    store.selectedKey = "";
    const res = await client.send("loadText", {
      filename: DEMO_SPEC_NAME,
      text: DEMO_SPEC_TEXT,
      target: store.target,
      mode: store.mode,
    });
    const st = await client.send("getState");
    store.files = st.files || [];
    await applyCompileResult(res);
    showToast("Demo spec loaded", "ok");
  } catch (err) {
    store.busy = false;
    showToast(err instanceof Error ? err.message : String(err), "err");
  }
}

const options = mountOptionsDrawer({
  onUploadFiles: (files) => void handleFiles(files),
  onFetchUrl: async (url, cfg) => {
    store.busy = true;
    try {
      store.selectedKey = "";
      const res = await client.send("loadUrl", {
        url,
        allowHttp: cfg.allowHttp,
        proxyUrl: cfg.proxyUrl,
        target: store.target,
        mode: store.mode,
      });
      const st = await client.send("getState");
      store.files = st.files || [];
      await applyCompileResult(res);
      store.optionsOpen = false;
    } catch (err) {
      store.busy = false;
      showToast(err instanceof Error ? err.message : String(err), "err");
    }
  },
  onRecompile: async () => {
    if (!store.entryPath) return;
    store.busy = true;
    try {
      const res = await client.send("loadEntry", {
        entryPath: store.entryPath,
        target: store.target,
        mode: store.mode,
      });
      await applyCompileResult(res);
    } catch (err) {
      store.busy = false;
      showToast(err instanceof Error ? err.message : String(err), "err");
    }
  },
  onToggleOpfs: async (enabled) => {
    await client.send("setPersist", { enabled });
  },
  onClearOpfs: async () => {
    await client.send("clearOpfs");
    showToast("OPFS cache cleared", "ok");
  },
  onRecycleWorker: async () => {
    await client.recycle();
    showToast("Worker recycled; linear memory reclaimed", "ok");
  },
});

const explorer = mountExplorerPane({
  onQuery: () => void refreshExplorer(),
  onSelectRow: (row) => void selectRow(row),
  onOpenDag: () => {
    store.centerView = "dag";
  },
  onOpenDiff: () => {
    store.centerView = "diff";
  },
});

const contract = mountContractPane({
  onLoadDemo: () => void loadDemo(),
  onOpenPicker: () => options.openFilePicker(),
  onMapAlias: async (missingRef, targetKey) => {
    store.busy = true;
    try {
      const res = await client.send("mapAliasAndReload", { missingRef, targetKey });
      await applyCompileResult(res);
      showToast(`Mapped ${missingRef} -> ${targetKey}`, "ok");
    } catch (err) {
      store.busy = false;
      showToast(err instanceof Error ? err.message : String(err), "err");
    }
  },
  onPasteInline: async (missingRef, text) => {
    store.busy = true;
    try {
      const res = await client.send("pasteInlineAndReload", { missingRef, text });
      const st = await client.send("getState");
      store.files = st.files || [];
      await applyCompileResult(res);
      showToast(`Saved inline ref ${missingRef}`, "ok");
    } catch (err) {
      store.busy = false;
      showToast(err instanceof Error ? err.message : String(err), "err");
    }
  },
  onSkipPartial: async (missingRef) => {
    store.busy = true;
    try {
      const res = await client.send("skipAndPartial", { ref: missingRef });
      await applyCompileResult(res);
      showToast(`Skipped ${missingRef} (partial mode)`, "info");
    } catch (err) {
      store.busy = false;
      showToast(err instanceof Error ? err.message : String(err), "err");
    }
  },
  onRunDiff: async () => {
    if (!store.specText || !store.diffHeadText.trim()) return;
    try {
      store.diffError = "";
      store.diffResult = await client.send("diff", {
        baseText: store.specText,
        headText: store.diffHeadText,
      });
    } catch (err) {
      store.diffError = err instanceof Error ? err.message : String(err);
    }
  },
  onSwitchDetail: () => {
    store.centerView = "detail";
  },
});

const composer = mountComposerPane({
  onDraftChange: () => void evaluateDraft(),
});

// Static 3-column hairline-sash stage via lmnop/layar
const stage = lay(
  {
    $schema: "https://unpkg.com/lmnop/schemas/layar.v1.json",
    views: {
      workbench: {
        explorer: { index: 0, min: 220 },
        contract: { index: 1, split: "right", of: "explorer", ratio: 0.25, min: 280 },
        composer: { index: 2, split: "right", of: "contract", ratio: 0.52, min: 300 },
      },
    },
    panes: {
      explorer: { state: {}, mount: () => explorer.el },
      contract: { state: {}, mount: () => contract.el },
      composer: { state: {}, mount: () => composer.el },
    },
  },
  {},
  {
    view: "workbench",
    fit: "contain",
    sash: { snap: 6, grips: false, junctions: false, resetOnDblClick: true },
  },
);

const brandSpec = lmn("span", { class: "top-spec" }, "No specification loaded");
const statusBadge = lmn("span", { class: "badge top-status" }, "IDLE");
const toastEl = lmn("div", { class: "toast", role: "status", "aria-live": "polite" }, "");

const header = lmn("header", { class: "topbar" }, [
  lmn("div", { class: "top-left" }, [
    lmn("span", { class: "brand mono" }, "apic"),
    brandSpec,
    statusBadge,
  ]),
  lmn("div", { class: "top-right" }, [
    lmn(
      "button",
      {
        type: "button",
        class: "ghost-btn xs",
        do: ({ on }) => on("click", () => options.openFilePicker()),
      },
      [icon("upload", 13), " Open"],
    ),
    lmn(
      "button",
      {
        type: "button",
        class: "ghost-btn xs",
        do: ({ on }) =>
          on("click", () => {
            store.optionsOpen = !store.optionsOpen;
          }),
      },
      [icon("sliders", 13), " Options"],
    ),
  ]),
]);

const appRoot = lmn(
  "div",
  {
    class: "app-shell",
    do: ({ on }) => [
      on("dragover", (ev) => {
        ev.preventDefault();
      }),
      on("drop", (ev) => {
        ev.preventDefault();
        if (ev.dataTransfer?.files?.length) void handleFiles(ev.dataTransfer.files);
      }),
    ],
  },
  [header, lmn("main", { class: "stage-host" }, stage), ...options.els, toastEl],
);

const appHost = document.getElementById("app");
if (appHost) appHost.replaceChildren(appRoot);

effect(() => {
  if (store.summary) {
    brandSpec.textContent = `${store.summary.protocol} · ${store.summary.info.title} v${store.summary.info.version} (${store.parseMs}ms)`;
  } else if (store.entryPath) {
    brandSpec.textContent = store.entryPath;
  } else {
    brandSpec.textContent = store.ready ? "Drop OpenAPI / WSDL / XSD / .zip" : store.progress;
  }
  statusBadge.className = `badge top-status ${
    store.status === "ok"
      ? "b-get"
      : store.status === "partial"
        ? "b-post"
        : store.status === "missing" || store.status === "error"
          ? "b-delete"
          : "b-schema"
  }`;
  statusBadge.textContent =
    store.status === "ok"
      ? "STRICT"
      : store.status === "partial"
        ? `PARTIAL · ${store.missing.length}`
        : store.status === "missing"
          ? `MISSING · ${store.missing.length}`
          : store.busy
            ? "WORKING"
            : "READY";

  toastEl.textContent = store.toast;
  toastEl.hidden = !store.toast;
  toastEl.dataset.kind = store.toastKind;
});

client
  .ensureInit()
  .then(async (info) => {
    store.ready = true;
    store.memoryBytes = info?.memoryBytes || 0;
    const st = await client.send("getState");
    store.files = st.files || [];
  })
  .catch((err) => {
    store.status = "error";
    showToast(err instanceof Error ? err.message : String(err), "err");
  });
