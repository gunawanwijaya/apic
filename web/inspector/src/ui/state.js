// @ts-check

import { signal } from "lmnop/op/signal";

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

export const store = signal({
  ready: false,
  busy: false,
  progress: "Booting apic.wasm…",
  toast: "",
  toastKind: "info",

  theme: /** @type {"system" | "light" | "dark"} */ (savedPrefs.theme || "dark"),
  density: /** @type {"comfort" | "compact"} */ (savedPrefs.density || "comfort"),
  mode: /** @type {"strict" | "partial"} */ (savedPrefs.mode || "strict"),
  target: /** @type {"3.2" | "3.1"} */ (savedPrefs.target || "3.2"),
  opfsPersist: Boolean(savedPrefs.opfsPersist),
  optionsOpen: false,

  // Active workspace / compilation state
  status: /** @type {"empty" | "ok" | "partial" | "missing" | "error"} */ ("empty"),
  error: "",
  entryPath: "",
  specText: "",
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
  /** @type {any} */
  selectedDetail: null,
  openOutcome: "201",

  // Composer state
  wireTab: /** @type {"http" | "curl" | "fetch"} */ ("http"),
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

export function persistPrefs() {
  try {
    localStorage.setItem(
      PREFS_KEY,
      JSON.stringify({
        theme: store.theme,
        density: store.density,
        mode: store.mode,
        target: store.target,
        opfsPersist: store.opfsPersist,
      }),
    );
  } catch {
    // Ignore storage quota / private mode failures.
  }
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
  const resolved =
    theme === "system"
      ? window.matchMedia("(prefers-color-scheme: light)").matches
        ? "light"
        : "dark"
      : theme;
  document.documentElement.dataset.theme = resolved;
  persistPrefs();
}

/** @param {"comfort" | "compact"} density */
export function applyDensity(density) {
  store.density = density;
  document.documentElement.dataset.density = density;
  persistPrefs();
}
