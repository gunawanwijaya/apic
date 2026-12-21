// @ts-check

import { batch, signal } from "lmnop/op/signal";

const PREFS_KEY = "apic.inspector.prefs.v1";

function loadPrefs() {
  try {
    const raw = localStorage.getItem(PREFS_KEY);
    return raw ? JSON.parse(raw) : {};
  } catch {
    return {};
  }
}

const savedPrefs = loadPrefs();
const themeOrder = /** @type {const} */ (["system", "light", "dark"]);
const systemMq =
  typeof window.matchMedia === "function"
    ? window.matchMedia("(prefers-color-scheme: light)")
    : null;

export const store = signal({
  ready: false,
  busy: false,
  progress: "Booting apic.wasm…",
  toast: "",
  toastKind: "info",

  theme: /** @type {"system" | "light" | "dark"} */ (
    themeOrder.includes(savedPrefs.theme) ? savedPrefs.theme : "system"
  ),
  mode: /** @type {"strict" | "partial"} */ (savedPrefs.mode === "partial" ? "partial" : "strict"),
  target: /** @type {"3.2" | "3.1"} */ (savedPrefs.target === "3.1" ? "3.1" : "3.2"),
  opfsPersist: savedPrefs.opfsPersist !== undefined ? Boolean(savedPrefs.opfsPersist) : true,
  moreOpen: false,

  // Active workspace / compilation state
  status: /** @type {"empty" | "ok" | "partial" | "missing" | "error"} */ ("empty"),
  error: "",
  entryPath: "",
  hasSpec: false,
  specBytes: 0,
  parseMs: 0,
  sourceFormat: "",
  /** @type {{ protocol: string, info: { title: string, version: string, description: string }, counts: { endpoints: number, operations: number, webhooks: number, schemas: number, auth: number } } | null} */
  summary: null,
  /** @type {Array<{ path: string, bytes: number }>} */
  files: [],
  /** @type {string[]} */
  missing: [],
  /** @type {any} */
  graph: null,
  /** @type {Record<string, string[]>} */
  suggestions: {},
  /** @type {{ convert: string, generate: string } | null} */
  cli: null,
  memoryBytes: 0,

  // Explorer state
  explorerGroup:
    /** @type {"all" | "endpoints" | "operations" | "webhooks" | "schemas" | "auth"} */ ("all"),
  explorerQuery: "",
  explorerTotal: 0,
  /** @type {Array<{ group: string, key: string, refKind: string, refIdx: number, badge: string, label: string, sub: string }>} */
  explorerRows: [],
  selectedKey: "",
  /** @type {"detail" | "dag" | "diff"} */
  centerView: "detail",
  /** @type {"explorer" | "contract" | "composer"} */
  mobileView: "contract",
  /** @type {any} */
  selectedDetail: null,
  openOutcome: "",

  // Composer state
  wireTab: /** @type {"http" | "curl" | "fetch"} */ ("http"),
  selectedServerUrl: "",
  selectedContentType: "",
  selectedAuthScheme: "",
  authValue: "",
  /** @type {Record<string, string>} */
  paramValues: {},
  bodyText: "",
  evaluatedBodyText: "",
  /** @type {{ ok: boolean, errorCount: number, warnCount: number, authIssue: string, paramIssues: Record<string, string>, bodyIssues: Array<{ severity: "err" | "warn", path: string, msg: string, start: number, end: number }> } | null} */
  validation: null,
  snippets: { http: "", curl: "", fetch: "" },

  // Diff view state
  diffHeadText: "",
  /** @type {any} */
  diffResult: null,
  diffError: "",
});

const WORKSPACE_KEY = "apic.inspector.workspace.v1";

/** @returns {{ entryPath: string, selectedKey: string, explorerGroup: string }} */
export function loadLastWorkspace() {
  try {
    const raw = localStorage.getItem(WORKSPACE_KEY);
    const parsed = raw ? JSON.parse(raw) : {};
    return {
      entryPath: typeof parsed?.entryPath === "string" ? parsed.entryPath : "",
      selectedKey: typeof parsed?.selectedKey === "string" ? parsed.selectedKey : "",
      explorerGroup: typeof parsed?.explorerGroup === "string" ? parsed.explorerGroup : "",
    };
  } catch {
    return { entryPath: "", selectedKey: "", explorerGroup: "" };
  }
}

/**
 * Persist non-sensitive active workspace coordinates (never auth credentials).
 * @param {string} entryPath
 * @param {string} selectedKey
 * @param {string} explorerGroup
 */
export function saveLastWorkspace(entryPath, selectedKey, explorerGroup) {
  if (!entryPath) return;
  try {
    localStorage.setItem(WORKSPACE_KEY, JSON.stringify({ entryPath, selectedKey, explorerGroup }));
  } catch {
    // Ignore storage quota / private mode failures.
  }
}

export function clearLastWorkspace() {
  try {
    localStorage.removeItem(WORKSPACE_KEY);
  } catch {
    // Ignore storage quota / private mode failures.
  }
}

export function persistPrefs() {
  try {
    localStorage.setItem(
      PREFS_KEY,
      JSON.stringify({
        theme: store.theme,
        mode: store.mode,
        target: store.target,
        opfsPersist: store.opfsPersist,
      }),
    );
  } catch {
    // Ignore storage quota / private mode failures.
  }
}

/** @param {boolean} [clearFiles] */
export function resetActiveSpecState(clearFiles = false) {
  batch(() => {
    store.status = "empty";
    store.error = "";
    store.entryPath = "";
    store.hasSpec = false;
    store.specBytes = 0;
    store.parseMs = 0;
    store.sourceFormat = "";
    store.summary = null;
    if (clearFiles) store.files = [];
    store.missing = [];
    store.graph = null;
    store.suggestions = {};
    store.cli = null;
    store.explorerRows = [];
    store.explorerTotal = 0;
    store.selectedKey = "";
    store.selectedDetail = null;
    store.openOutcome = "";
    store.centerView = "detail";
    store.mobileView = "contract";
    store.selectedServerUrl = "";
    store.selectedContentType = "";
    store.selectedAuthScheme = "";
    store.authValue = "";
    store.paramValues = {};
    store.bodyText = "";
    store.evaluatedBodyText = "";
    store.validation = null;
    store.snippets = { http: "", curl: "", fetch: "" };
    store.diffResult = null;
    store.diffError = "";
  });
}

/** @type {number | undefined} */
let toastTimer;

/**
 * @param {string} msg
 * @param {"info" | "ok" | "err"} [kind]
 */
export function showToast(msg, kind = "info") {
  store.toast = msg;
  store.toastKind = kind;
  if (toastTimer !== undefined) window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => {
    store.toast = "";
  }, 3200);
}

/** @param {"system" | "light" | "dark"} theme */
export function applyTheme(theme) {
  store.theme = theme;
  const resolved = theme === "system" ? (systemMq?.matches ? "light" : "dark") : theme;
  document.documentElement.dataset.theme = resolved;
  persistPrefs();
}

export function cycleTheme() {
  const idx = themeOrder.indexOf(store.theme);
  const next = themeOrder[(idx + 1) % themeOrder.length];
  applyTheme(next);
}

if (systemMq) {
  systemMq.addEventListener("change", () => {
    if (store.theme === "system") {
      document.documentElement.dataset.theme = systemMq.matches ? "light" : "dark";
    }
  });
}
