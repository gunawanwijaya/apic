// @ts-check

import { lay } from "lmnop/layar";
import { lmn } from "lmnop/lmn";
import { batch, effect } from "lmnop/op/signal";
import { createInspectorClient } from "./client.js";
import { DEMO_SPEC_NAME, DEMO_SPEC_TEXT } from "./demo.js";
import { icon } from "./icons.js";
import { mountMorePopover } from "./more.js";
import { mountComposerPane } from "./panes/composer.js";
import { mountContractPane } from "./panes/contract.js";
import { mountExplorerPane } from "./panes/explorer.js";
import {
  applyTheme,
  clearLastWorkspace,
  loadLastWorkspace,
  persistPrefs,
  resetActiveSpecState,
  saveLastWorkspace,
  showToast,
  store,
} from "./state.js";

applyTheme(store.theme);

const client = createInspectorClient({
  getPersist: () => store.opfsPersist,
  onProgress: (p) => {
    store.progress = p.note ? `${p.phase} (${p.note})` : p.phase;
  },
});

const EXPLORER_PAGE_SIZE = 200;
let evalSeq = 0;
let explorerSeq = 0;
let pendingRestoreKey = "";
let pendingRestoreGroup = "";

/** @param {any} res */
async function applyCompileResult(res) {
  if (!res) return;
  batch(() => {
    store.busy = false;
    store.entryPath = res.entryPath || store.entryPath;
    store.status = res.status;
    store.error = res.error || "";
    store.summary = res.summary || null;
    store.hasSpec = Boolean(res.hasSpec ?? res.specText);
    store.specBytes = res.specBytes || 0;
    store.parseMs = res.parseMs || 0;
    store.sourceFormat = res.sourceFormat || "";
    store.missing = res.missing || [];
    store.graph = res.graph || null;
    store.suggestions = res.suggestions || {};
    store.cli = res.cli || null;
    store.memoryBytes = res.memoryBytes || 0;
    if (res.status === "missing") {
      store.centerView = "dag";
      store.mobileView = "contract";
      store.selectedDetail = null;
      store.selectedKey = "";
    } else if (store.centerView === "dag" && store.missing.length === 0) {
      store.centerView = "detail";
    }
  });

  if (res.status === "ok" || res.status === "partial") {
    if (
      pendingRestoreGroup &&
      ["all", "endpoints", "operations", "webhooks", "schemas", "auth"].includes(
        pendingRestoreGroup,
      )
    ) {
      store.explorerGroup = /** @type {any} */ (pendingRestoreGroup);
    }
    pendingRestoreGroup = "";
    await refreshExplorer();
    const restoreKey = pendingRestoreKey;
    pendingRestoreKey = "";
    let restoreRow = restoreKey
      ? store.explorerRows.find((r) => r.key === restoreKey) || null
      : null;
    if (restoreKey && !restoreRow && store.explorerGroup !== "all") {
      store.explorerGroup = "all";
      await refreshExplorer();
      restoreRow = store.explorerRows.find((r) => r.key === restoreKey) || null;
    }
    const stillExists =
      store.selectedKey && store.explorerRows.some((r) => r.key === store.selectedKey);
    if (restoreRow) {
      await selectRow(restoreRow);
    } else if (!stillExists) {
      const firstOp =
        store.explorerRows.find((r) => r.refKind === "operation" || r.refKind === "webhook") ||
        store.explorerRows[0];
      if (firstOp) await selectRow(firstOp);
      else {
        store.selectedKey = "";
        store.selectedDetail = null;
      }
    }
    if (store.opfsPersist && store.entryPath) {
      saveLastWorkspace(store.entryPath, store.selectedKey, store.explorerGroup);
    }
  } else {
    store.explorerRows = [];
    store.explorerTotal = 0;
  }
}

async function refreshExplorer() {
  const seq = ++explorerSeq;
  const res = await client.send("queryExplorer", {
    group: store.explorerGroup,
    query: store.explorerQuery,
    offset: 0,
    limit: EXPLORER_PAGE_SIZE,
  });
  if (seq !== explorerSeq) return;
  batch(() => {
    store.explorerRows = res.rows || [];
    store.explorerTotal = res.total || 0;
  });
}

async function loadMoreExplorer() {
  const seq = ++explorerSeq;
  const offset = store.explorerRows.length;
  if (offset >= store.explorerTotal) return;
  const res = await client.send("queryExplorer", {
    group: store.explorerGroup,
    query: store.explorerQuery,
    offset,
    limit: EXPLORER_PAGE_SIZE,
  });
  if (seq !== explorerSeq) return;
  const nextRows = res.rows || [];
  batch(() => {
    store.explorerRows = [...store.explorerRows, ...nextRows];
    store.explorerTotal = res.total || 0;
  });
}

/** @param {{ key: string, refKind: string, refIdx: number }} row */
async function selectRow(row) {
  const detail = await client.send("inspect", { refKind: row.refKind, refIdx: row.refIdx });
  batch(() => {
    store.selectedKey = row.key;
    store.centerView = "detail";
    store.mobileView = "contract";
    store.selectedDetail = detail;
    if (detail?.data?.responses?.length) {
      store.openOutcome = detail.data.responses[0].status;
    } else {
      store.openOutcome = "";
    }
    if (detail?.kind === "operation" || detail?.kind === "webhook") {
      store.selectedContentType = detail.data?.requestContentType || "";
      const srvs = detail.data?.servers || [];
      if (!srvs.some((/** @type {any} */ s) => s.url === store.selectedServerUrl)) {
        store.selectedServerUrl = detail.data?.serverUrl || "";
      }
      store.bodyText = detail.data?.requestSampleText || "";
      store.evaluatedBodyText = "";
      store.paramValues = {};
      store.validation = null;
      const schemes = detail.data?.securitySchemes || [];
      if (!schemes.some((/** @type {any} */ s) => s.name === store.selectedAuthScheme)) {
        store.selectedAuthScheme = schemes[0]?.name || "";
      }
    }
  });
  if (
    store.opfsPersist &&
    store.entryPath &&
    (store.status === "ok" || store.status === "partial")
  ) {
    saveLastWorkspace(store.entryPath, row.key, store.explorerGroup);
  }
  if (detail?.kind === "operation" || detail?.kind === "webhook") {
    await evaluateDraft();
  }
}

async function evaluateDraft() {
  const detail = store.selectedDetail;
  if (!detail || (detail.kind !== "operation" && detail.kind !== "webhook")) return;
  const seq = ++evalSeq;
  const draftBody = store.bodyText;
  const authVal = store.authValue.trim();
  const schemes = detail.data?.securitySchemes || [];
  const authScheme =
    schemes.find((/** @type {any} */ s) => s.name === store.selectedAuthScheme) || schemes[0];
  const schemeLow = String(authScheme?.scheme || "").toLowerCase();

  const authHeader =
    authScheme && authVal
      ? authScheme.type === "oauth2" || authScheme.type === "openIdConnect"
        ? { name: "Authorization", value: `Bearer ${authVal}` }
        : authScheme.type === "http" && schemeLow === "bearer"
          ? { name: "Authorization", value: `Bearer ${authVal}` }
          : authScheme.type === "http" && schemeLow === "basic"
            ? { name: "Authorization", value: `Basic ${authVal}` }
            : authScheme.type === "http" && authScheme.scheme
              ? { name: "Authorization", value: `${authScheme.scheme} ${authVal}` }
              : authScheme.type === "apiKey" && authScheme.in === "header" && authScheme.paramName
                ? { name: authScheme.paramName, value: authVal }
                : null
      : null;

  const authQuery =
    authScheme &&
    authVal &&
    authScheme.type === "apiKey" &&
    authScheme.in === "query" &&
    authScheme.paramName
      ? { name: authScheme.paramName, value: authVal }
      : null;

  const authCookie =
    authScheme &&
    authVal &&
    authScheme.type === "apiKey" &&
    authScheme.in === "cookie" &&
    authScheme.paramName
      ? { name: authScheme.paramName, value: authVal }
      : null;

  const out = await client.send("evaluateComposer", {
    direction: detail.kind,
    opIdx: detail.idx,
    contentType: store.selectedContentType || detail.data?.requestContentType || "",
    bodyText: draftBody,
    params: store.paramValues,
    authValue: store.authValue,
    authHeader,
    authQuery,
    authCookie,
    serverUrl: store.selectedServerUrl || detail.data?.serverUrl || "",
  });
  if (seq !== evalSeq) return;
  batch(() => {
    store.evaluatedBodyText = draftBody;
    store.validation = out.validation;
    store.snippets = out.snippets;
  });
}

/** @param {string} entry */
async function switchEntry(entry) {
  if (!entry) return;
  store.busy = true;
  try {
    resetActiveSpecState(false);
    const res = await client.send("loadEntry", {
      entryPath: entry,
      target: "3.2",
      mode: store.mode,
    });
    await applyCompileResult(res);
  } catch (err) {
    store.busy = false;
    store.status = "error";
    store.error = err instanceof Error ? err.message : String(err);
    showToast(store.error, "err");
  }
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
      if (!isHealing && entry !== store.entryPath) {
        resetActiveSpecState(false);
      }
      const mode = isHealing && store.status === "partial" ? "partial" : store.mode;
      const res = await client.send("loadEntry", { entryPath: entry, target: "3.2", mode });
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
    resetActiveSpecState(false);
    const res = await client.send("loadText", {
      filename: DEMO_SPEC_NAME,
      text: DEMO_SPEC_TEXT,
      target: "3.2",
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

async function recompileActive() {
  if (!store.entryPath) return;
  store.busy = true;
  try {
    const res = await client.send("loadEntry", {
      entryPath: store.entryPath,
      target: "3.2",
      mode: store.mode,
    });
    await applyCompileResult(res);
  } catch (err) {
    store.busy = false;
    showToast(err instanceof Error ? err.message : String(err), "err");
  }
}

const moreBtn = lmn(
  "button",
  {
    type: "button",
    class: "ghost-btn icon-btn",
    "aria-label": "More actions",
    "aria-haspopup": "dialog",
    "aria-expanded": "false",
    title: "More actions",
    do: ({ on }) =>
      on("click", () => {
        store.moreOpen = !store.moreOpen;
      }),
  },
  icon("more", 15),
);

/** @param {string} url @param {{ allowHttp: boolean, proxyUrl: string }} cfg */
async function fetchRemoteUrl(url, cfg) {
  store.busy = true;
  try {
    resetActiveSpecState(false);
    const res = await client.send("loadUrl", {
      url,
      allowHttp: cfg.allowHttp,
      proxyUrl: cfg.proxyUrl,
      target: "3.2",
      mode: store.mode,
    });
    const st = await client.send("getState");
    store.files = st.files || [];
    await applyCompileResult(res);
    store.moreOpen = false;
  } catch (err) {
    store.busy = false;
    showToast(err instanceof Error ? err.message : String(err), "err");
  }
}

/** @param {string} filename @param {string} text */
function downloadJsonFile(filename, text) {
  const blob = new Blob([text], { type: "application/json;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  document.body.append(a);
  a.click();
  a.remove();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}

const more = mountMorePopover({
  triggerEl: moreBtn,
  onUploadFiles: (files) => void handleFiles(files),
  onFetchUrl: (url, cfg) => void fetchRemoteUrl(url, cfg),
  onExportSpec: async () => {
    if (!store.hasSpec) {
      showToast("Load a specification first to export JSON", "err");
      return;
    }
    try {
      const out = await client.send("exportSpec", { target: store.target });
      downloadJsonFile(out.filename, out.text);
      showToast(`Downloaded ${out.filename}`, "ok");
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err), "err");
    }
  },
  onOpenDiff: () => {
    store.centerView = "diff";
    store.mobileView = "contract";
  },
  onSetMode: (m) => {
    if (store.mode === m) return;
    store.mode = m;
    persistPrefs();
    void recompileActive();
  },
  onToggleOpfs: async (enabled) => {
    await client.send("setPersist", { enabled });
    if (!enabled) {
      clearLastWorkspace();
    } else if (store.entryPath && (store.status === "ok" || store.status === "partial")) {
      saveLastWorkspace(store.entryPath, store.selectedKey, store.explorerGroup);
    }
  },
  onClearWorkspace: async () => {
    await client.send("clearWorkspace");
    clearLastWorkspace();
    resetActiveSpecState(true);
    try {
      if (window.location.hash) {
        window.history.replaceState(null, "", window.location.pathname + window.location.search);
      }
    } catch {
      // Ignore restricted history contexts.
    }
    showToast("Workspace cleared", "info");
  },
  onRecycleWorker: async () => {
    const info = await client.recycle();
    const st = await client.send("getState");
    resetActiveSpecState(true);
    store.files = st.files || [];
    store.memoryBytes = info?.memoryBytes || 0;
    showToast("Worker recycled; linear memory reclaimed", "ok");
  },
});

let suppressHistoryPush = false;
let replaceNextHistory = false;

/** @returns {{ key: string, refKind: string, refIdx: number } | null} */
function currentRowSnapshot() {
  const key = store.selectedKey;
  const det = store.selectedDetail;
  if (!key || !det) return null;
  const idx =
    typeof det.idx === "number" ? det.idx : Number.parseInt(key.split(":")[1] || "0", 10) || 0;
  return { key, refKind: det.kind, refIdx: idx };
}

/** @param {string} key */
function hashUrlForKey(key) {
  return `${window.location.pathname}${window.location.search}#key=${encodeURIComponent(key)}`;
}

/** @param {{ key: string, refKind: string, refIdx: number }} row */
function navigateToRow(row) {
  const entry = store.entryPath || "";
  const same = row.key === store.selectedKey && store.centerView === "detail";
  if (same) {
    store.mobileView = "contract";
    replaceNextHistory = false;
    return;
  }
  const nextState = {
    apicRow: { key: row.key, refKind: row.refKind, refIdx: row.refIdx },
    entryPath: entry,
  };
  if (!suppressHistoryPush && !same) {
    try {
      if (!window.history.state?.apicRow) {
        const cur = currentRowSnapshot();
        if (cur) {
          window.history.replaceState(
            { apicRow: cur, entryPath: entry },
            "",
            hashUrlForKey(cur.key),
          );
        }
      }
      if (replaceNextHistory) {
        window.history.replaceState(nextState, "", hashUrlForKey(row.key));
      } else {
        window.history.pushState(nextState, "", hashUrlForKey(row.key));
      }
    } catch {
      // History API may be restricted in sandboxed contexts; fail gracefully.
    }
  }
  replaceNextHistory = false;
  void selectRow(row);
}

window.addEventListener("popstate", (ev) => {
  const st = ev.state;
  if (!st?.apicRow) return;
  if ((st.entryPath || "") !== (store.entryPath || "")) return;
  suppressHistoryPush = true;
  try {
    void selectRow(st.apicRow);
  } finally {
    suppressHistoryPush = false;
  }
});

const explorer = mountExplorerPane({
  onQuery: () => void refreshExplorer(),
  onLoadMore: () => void loadMoreExplorer(),
  onSelectRow: (row) => navigateToRow(row),
  onOpenDag: () => {
    store.centerView = "dag";
    store.mobileView = "contract";
  },
  onFocusSearch: () => {
    store.mobileView = "explorer";
  },
});

const contract = mountContractPane({
  onLoadDemo: () => void loadDemo(),
  onOpenPicker: () => more.openFilePicker(),
  onFetchUrl: (url, cfg) => void fetchRemoteUrl(url, cfg),
  onMobileExplorer: () => {
    store.mobileView = "explorer";
  },
  onMobileComposer: () => {
    store.mobileView = "composer";
  },
  onInspectPointer: (pointer) => client.send("inspectPointer", { pointer }),
  onJumpToSchema: (schemaName, schemaIdx) =>
    navigateToRow({ key: `schema:${schemaName}`, refKind: "schema", refIdx: schemaIdx }),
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
  onExportGraph: async () => {
    try {
      const out = await client.send("exportGraph");
      downloadJsonFile(out.filename, out.text);
      showToast(`Downloaded ${out.filename}`, "ok");
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err), "err");
    }
  },
  onRunDiff: async () => {
    if (!store.hasSpec) {
      store.diffResult = null;
      store.diffError = "Load a base specification first before running Semantic Diff.";
      return;
    }
    if (!store.diffHeadText.trim()) {
      store.diffResult = null;
      store.diffError = "Paste a head specification to compare against the active base.";
      return;
    }
    try {
      store.diffError = "";
      store.diffResult = await client.send("diff", {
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
  onMobileContract: () => {
    store.mobileView = "contract";
  },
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
    sash: { snap: 6, grips: true, junctions: false, resetOnDblClick: true },
  },
);

const brandSpec = lmn("span", { class: "top-spec" }, "No specification loaded");
const entrySelect = lmn("select", {
  id: "apic-entry-select",
  name: "entryPath",
  class: "entry-select mono",
  "aria-label": "Active entry file",
  hidden: "hidden",
  do: ({ el, on }) =>
    on("change", () => {
      if (el.value) void switchEntry(el.value);
    }),
});
const statusBadge = lmn(
  "button",
  {
    type: "button",
    class: "badge top-status",
    do: ({ on }) =>
      on("click", () => {
        if (store.missing.length > 0) store.centerView = "dag";
      }),
  },
  "IDLE",
);
const themeChoices = /** @type {Array<["light" | "system" | "dark", string, string]>} */ ([
  ["light", "sun", "Light"],
  ["system", "monitor", "System"],
  ["dark", "moon", "Dark"],
]);
const themeBtns = themeChoices.map(([val, ico, label]) =>
  lmn(
    "button",
    {
      type: "button",
      role: "radio",
      class: "top-seg-btn icon-seg-btn",
      "data-theme-choice": val,
      "aria-label": `Theme: ${label}`,
      "aria-checked": "false",
      title: `Theme: ${label}`,
      do: ({ on }) => on("click", () => applyTheme(val)),
    },
    icon(ico, 14),
  ),
);
const themeSeg = lmn(
  "div",
  { class: "top-seg theme-seg", role: "radiogroup", "aria-label": "Theme" },
  themeBtns,
);

const toastEl = lmn(
  "div",
  { class: "toast", role: "status", "aria-live": "polite", hidden: "hidden" },
  "",
);

const SVG_NS = "http://www.w3.org/2000/svg";
/** @param {string} tag @param {Record<string, string>} attrs */
const svgEl = (tag, attrs) => {
  const el = document.createElementNS(SVG_NS, tag);
  for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, v);
  return el;
};
const brandMark = svgEl("svg", {
  class: "brand-mark",
  viewBox: "0 0 64 64",
  width: "18",
  height: "18",
  fill: "none",
  "aria-hidden": "true",
});
brandMark.append(
  svgEl("path", {
    d: "M5 11.5L20 20.5",
    stroke: "#e85d22",
    "stroke-width": "6.5",
    "stroke-linecap": "round",
  }),
  svgEl("path", {
    d: "M5 32H20",
    stroke: "#1d9bf0",
    "stroke-width": "6.5",
    "stroke-linecap": "round",
  }),
  svgEl("path", {
    d: "M5 52.5L20 43.5",
    stroke: "#00a878",
    "stroke-width": "6.5",
    "stroke-linecap": "round",
  }),
  svgEl("path", {
    d: "M39 27.25H55.5a4.75 4.75 0 0 1 0 9.5H39Z",
    fill: "currentColor",
  }),
  svgEl("polygon", {
    points: "23,5 39,14 39,50 23,59",
    stroke: "currentColor",
    fill: "none",
    "stroke-width": "5.5",
    "stroke-linejoin": "round",
  }),
);

const header = lmn("header", { class: "topbar" }, [
  lmn("div", { class: "top-left" }, [
    lmn("span", { class: "brand mono" }, [brandMark, "apic"]),
    entrySelect,
    brandSpec,
    statusBadge,
  ]),
  lmn("div", { class: "top-right" }, [
    themeSeg,
    lmn(
      "button",
      {
        type: "button",
        class: "ghost-btn xs",
        do: ({ on }) => on("click", () => more.openFilePicker()),
      },
      [icon("upload", 13), " Open"],
    ),
    moreBtn,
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
  [header, lmn("main", { class: "stage-host" }, stage), ...more.els, toastEl],
);

const appHost = document.getElementById("app");
if (appHost) appHost.replaceChildren(appRoot);

// Pure directional 3-pane keyboard navigation:
// - ArrowUp / ArrowDown step row-by-row inside the active pane
// - ArrowLeft / ArrowRight step across paired controls ([> Type] <-> [↗]) before crossing panes
// - [ and ] switch panes directly without hijacking native Tab / Shift+Tab
// - Space toggles expand/collapse on disclosure buttons (struct pills & response cards)
// - Escape blurs Composer inputs back to pane navigation
(() => {
  const CONTRACT_ROW_SEL =
    ".contract-body .type-pill-btn, .contract-body .outcome-toggle, .contract-body .pill-btn";
  const COMPOSER_ITEM_SEL =
    ".composer-body input, .composer-body select, .composer-body textarea, .composer-body button";

  /** @param {HTMLElement} container @param {string} selector */
  const visibleItems = (container, selector) =>
    Array.from(container.querySelectorAll(selector)).filter((el) => {
      const h = /** @type {HTMLElement} */ (el);
      return !h.hasAttribute("disabled") && h.offsetParent !== null;
    });

  /** @param {HTMLElement} el */
  const focusEl = (el) => {
    el.focus();
    el.scrollIntoView({ block: "nearest" });
  };

  const focusExplorer = () => {
    const active = /** @type {HTMLElement | null} */ (
      explorer.el.querySelector(".exp-row.is-selected") || explorer.el.querySelector(".exp-row")
    );
    if (active) focusEl(active);
  };

  const focusContract = () => {
    const items = visibleItems(contract.el, CONTRACT_ROW_SEL);
    const target = /** @type {HTMLElement | null} */ (
      items[0] || contract.el.querySelector(".contract-body")
    );
    if (target) focusEl(target);
  };

  const focusComposer = () => {
    const items = visibleItems(composer.el, COMPOSER_ITEM_SEL);
    const target = /** @type {HTMLElement | null} */ (
      items[0] || composer.el.querySelector(".composer-body")
    );
    if (target) focusEl(target);
  };

  /** @param {KeyboardEvent} ev */
  window.addEventListener("keydown", (ev) => {
    if (store.moreOpen || ev.ctrlKey || ev.metaKey || ev.altKey) return;
    const active = /** @type {HTMLElement | null} */ (document.activeElement);
    if (!active) return;

    const isTextControl =
      active.tagName === "INPUT" ||
      active.tagName === "TEXTAREA" ||
      active.tagName === "SELECT" ||
      active.isContentEditable;

    if (ev.key === "Escape" && isTextControl && composer.el.contains(active)) {
      ev.preventDefault();
      active.blur();
      const body = /** @type {HTMLElement | null} */ (composer.el.querySelector(".composer-body"));
      body?.focus();
      return;
    }
    if (isTextControl) return;

    const inExplorer = explorer.el.contains(active);
    const inContract = contract.el.contains(active);
    const inComposer = composer.el.contains(active);

    if (ev.key === "[" || ev.key === "]") {
      ev.preventDefault();
      if (ev.key === "]") {
        if (inExplorer) focusContract();
        else if (inContract) focusComposer();
        else focusExplorer();
      } else {
        if (inComposer) focusContract();
        else if (inContract) focusExplorer();
        else focusComposer();
      }
      return;
    }

    const onBody = active === document.body || active === document.documentElement;
    if (inExplorer || (onBody && store.explorerRows.length > 0)) {
      const rows = visibleItems(explorer.el, ".exp-row");
      const idx = inExplorer
        ? rows.indexOf(active)
        : rows.findIndex((r) => r.classList.contains("is-selected"));
      if (ev.key === "ArrowDown" || ev.key === "ArrowUp") {
        if (rows.length === 0) return;
        ev.preventDefault();
        const nextIdx =
          idx === -1
            ? 0
            : Math.max(0, Math.min(rows.length - 1, idx + (ev.key === "ArrowDown" ? 1 : -1)));
        const nextRow = /** @type {HTMLButtonElement} */ (rows[nextIdx]);
        if (nextIdx === idx) {
          if (!inExplorer) focusEl(nextRow);
          return;
        }
        replaceNextHistory = true;
        nextRow.click();
        focusEl(nextRow);
        return;
      }
      if (ev.key === "ArrowRight") {
        ev.preventDefault();
        focusContract();
        return;
      }
      if (inExplorer) return;
    }

    if (inContract) {
      if (ev.key === " " && active.matches(".type-pill-btn, .outcome-toggle")) {
        ev.preventDefault();
        active.click();
        return;
      }
      if (ev.key === "ArrowRight") {
        if (active.classList.contains("type-pill-btn")) {
          const sibJump = /** @type {HTMLElement | null} */ (
            active.closest(".type-pill-group")?.querySelector(".icon-link-btn") || null
          );
          if (sibJump && sibJump.offsetParent !== null) {
            ev.preventDefault();
            focusEl(sibJump);
            return;
          }
        }
        ev.preventDefault();
        focusComposer();
        return;
      }
      if (ev.key === "ArrowLeft") {
        if (active.classList.contains("icon-link-btn")) {
          const sibPill = /** @type {HTMLElement | null} */ (
            active.closest(".type-pill-group")?.querySelector(".type-pill-btn") || null
          );
          if (sibPill && sibPill.offsetParent !== null) {
            ev.preventDefault();
            focusEl(sibPill);
            return;
          }
        }
        ev.preventDefault();
        focusExplorer();
        return;
      }
      if (ev.key === "ArrowDown" || ev.key === "ArrowUp") {
        const items = visibleItems(contract.el, CONTRACT_ROW_SEL);
        const body = /** @type {HTMLElement | null} */ (
          contract.el.querySelector(".contract-body")
        );
        if (items.length === 0) {
          if (body) {
            ev.preventDefault();
            body.scrollBy({ top: ev.key === "ArrowDown" ? 80 : -80 });
          }
          return;
        }
        ev.preventDefault();
        const anchor = active.classList.contains("icon-link-btn")
          ? /** @type {HTMLElement} */ (
              active.closest(".type-pill-group")?.querySelector(".type-pill-btn") || active
            )
          : active;
        const idx = items.indexOf(anchor);
        const nextIdx =
          idx === -1
            ? 0
            : Math.max(0, Math.min(items.length - 1, idx + (ev.key === "ArrowDown" ? 1 : -1)));
        focusEl(/** @type {HTMLElement} */ (items[nextIdx]));
        return;
      }
      return;
    }

    if (inComposer) {
      if (ev.key === "ArrowLeft") {
        ev.preventDefault();
        focusContract();
        return;
      }
      if (ev.key === "ArrowDown" || ev.key === "ArrowUp") {
        const items = visibleItems(composer.el, COMPOSER_ITEM_SEL);
        const idx = items.indexOf(active);
        if (items.length > 0 && idx !== -1) {
          ev.preventDefault();
          const nextIdx = Math.max(
            0,
            Math.min(items.length - 1, idx + (ev.key === "ArrowDown" ? 1 : -1)),
          );
          focusEl(/** @type {HTMLElement} */ (items[nextIdx]));
        } else {
          const body = /** @type {HTMLElement | null} */ (
            composer.el.querySelector(".composer-body")
          );
          if (body) {
            ev.preventDefault();
            body.scrollBy({ top: ev.key === "ArrowDown" ? 80 : -80 });
          }
        }
      }
    }
  });
})();

effect(() => {
  const specFiles = store.files
    .map((f) => f.path)
    .filter((p) => /\.(wsdl|ya?ml|json|xsd)$/i.test(p));
  const showSelect = specFiles.length > 1 || (specFiles.length === 1 && !store.entryPath);
  entrySelect.hidden = !showSelect;

  if (showSelect) {
    const placeholder = !store.entryPath
      ? [
          lmn(
            "option",
            { value: "", selected: "selected" },
            `Restore workspace (${specFiles.length})…`,
          ),
        ]
      : [];
    /** @type {Map<string, string[]>} */
    const groups = new Map();
    for (const fp of specFiles) {
      const slash = fp.indexOf("/");
      const grp = slash === -1 ? "Workspace" : fp.slice(0, slash);
      const list = groups.get(grp) || [];
      list.push(fp);
      groups.set(grp, list);
    }
    /** @param {string} p */
    const entryRank = (p) => (/\.xsd$/i.test(p) ? 1 : 0);
    const groupKeys = Array.from(groups.keys()).sort((a, b) =>
      a === "Workspace" ? -1 : b === "Workspace" ? 1 : a.localeCompare(b),
    );
    const groupedNodes =
      groupKeys.length === 1 && groupKeys[0] === "Workspace"
        ? (groups.get("Workspace") || [])
            .sort((a, b) => entryRank(a) - entryRank(b) || a.localeCompare(b))
            .map((fp) =>
              lmn(
                "option",
                { value: fp, selected: fp === store.entryPath ? "selected" : undefined },
                fp,
              ),
            )
        : groupKeys.map((grp) => {
            const items = (groups.get(grp) || []).sort(
              (a, b) => entryRank(a) - entryRank(b) || a.localeCompare(b),
            );
            return lmn(
              "optgroup",
              { label: grp },
              items.map((fp) =>
                lmn(
                  "option",
                  { value: fp, selected: fp === store.entryPath ? "selected" : undefined },
                  grp === "Workspace" ? fp : fp.slice(grp.length + 1),
                ),
              ),
            );
          });
    entrySelect.replaceChildren(...placeholder, ...groupedNodes);
    entrySelect.value = store.entryPath || "";
    entrySelect.title = store.summary
      ? `${store.summary.protocol} · ${store.summary.info.title} v${store.summary.info.version} (${store.parseMs}ms)`
      : store.entryPath || "Select a restored workspace file";
  }

  if (store.summary) {
    const label = `${store.summary.info.title} v${store.summary.info.version} (${store.parseMs}ms)`;
    brandSpec.textContent = label;
    brandSpec.title = `${store.summary.protocol} · ${label}`;
    brandSpec.hidden = false;
  } else if (store.entryPath && !showSelect) {
    brandSpec.textContent = store.entryPath;
    brandSpec.title = store.entryPath;
    brandSpec.hidden = false;
  } else if (!showSelect) {
    brandSpec.textContent = store.ready ? "Drop OpenAPI / WSDL / XSD / .zip" : store.progress;
    brandSpec.title = "";
    brandSpec.hidden = false;
  } else {
    brandSpec.textContent = "";
    brandSpec.hidden = true;
  }

  for (const btn of themeBtns) {
    const active = btn.dataset.themeChoice === store.theme;
    btn.classList.toggle("is-active", active);
    btn.setAttribute("aria-checked", String(active));
  }

  const stMeta =
    store.status === "ok"
      ? { cls: "b-ok", ico: "check", text: "STRICT" }
      : store.status === "partial"
        ? { cls: "b-warn", ico: "alert", text: `PARTIAL · ${store.missing.length}` }
        : store.status === "missing"
          ? { cls: "b-err", ico: "circleX", text: `MISSING · ${store.missing.length}` }
          : store.busy
            ? { cls: "b-info", ico: "refresh", text: "WORKING" }
            : store.status === "error"
              ? { cls: "b-err", ico: "circleX", text: "ERROR" }
              : { cls: "b-neutral", ico: "info", text: "READY" };
  statusBadge.className = `badge top-status ${stMeta.cls}`;
  statusBadge.replaceChildren(icon(stMeta.ico, 13), stMeta.text);
  statusBadge.disabled = store.missing.length === 0;

  appRoot.dataset.mobileView = store.mobileView;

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
    if (store.opfsPersist && store.files.length > 0) {
      const saved = loadLastWorkspace();
      const targetEntry =
        saved.entryPath && store.files.some((f) => f.path === saved.entryPath)
          ? saved.entryPath
          : "";
      if (targetEntry) {
        const hashMatch = /^#key=(.+)$/.exec(window.location.hash || "");
        pendingRestoreKey = hashMatch ? decodeURIComponent(hashMatch[1]) : saved.selectedKey || "";
        pendingRestoreGroup = saved.explorerGroup || "";
        await switchEntry(targetEntry);
      }
    }
  })
  .catch((err) => {
    store.status = "error";
    showToast(err instanceof Error ? err.message : String(err), "err");
  });
