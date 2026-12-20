// @ts-check

import { lmn } from "lmnop/lmn";

const TOKEN_RE =
  /("(?:\\.|[^"\\])*")(\s*:)?|\b(true|false|null)\b|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/g;

/**
 * Merge and clamp issue spans against 0..len so overlapping spans never duplicate chars.
 * @param {number} len
 * @param {Array<{ severity: "err" | "warn", msg: string, start: number, end: number }>} issues
 * @returns {Array<{ start: number, end: number, severity: "err" | "warn", title: string }>}
 */
function normalizeSpans(len, issues) {
  if (!Array.isArray(issues) || issues.length === 0 || len === 0) return [];
  const raw = issues
    .map((it) => {
      const s = Math.max(0, Math.min(len - 1, Math.floor(it.start || 0)));
      const e = Math.max(s + 1, Math.min(len, Math.floor(it.end || s + 1)));
      return { start: s, end: e, severity: it.severity, title: it.msg };
    })
    .sort((a, b) => a.start - b.start || (a.severity === "err" ? -1 : 1));

  /** @type {Array<{ start: number, end: number, severity: "err" | "warn", title: string }>} */
  const out = [];
  for (const r of raw) {
    const prev = out[out.length - 1];
    if (!prev || r.start >= prev.end) {
      out.push(r);
      continue;
    }
    if (r.severity === "err" && prev.severity === "warn") {
      prev.severity = "err";
    }
    prev.title = `${prev.title}; ${r.title}`;
    if (r.end > prev.end) prev.end = r.end;
  }
  return out;
}

/**
 * Classify each character index inside a JSON string with a token class.
 * @param {string} text
 * @returns {string[]}
 */
function tokenizeClasses(text) {
  /** @type {string[]} */
  const kinds = new Array(text.length).fill("");
  TOKEN_RE.lastIndex = 0;
  let m = TOKEN_RE.exec(text);
  while (m !== null) {
    if (m[1]) {
      const cls = m[2] ? "tk-key" : "tk-str";
      for (let i = m.index; i < m.index + m[1].length; i++) kinds[i] = cls;
    } else if (m[3]) {
      const cls = m[3] === "null" ? "tk-null" : "tk-bool";
      for (let i = m.index; i < m.index + m[0].length; i++) kinds[i] = cls;
    } else {
      for (let i = m.index; i < m.index + m[0].length; i++) kinds[i] = "tk-num";
    }
    m = TOKEN_RE.exec(text);
  }
  return kinds;
}

/**
 * Render safe DOM nodes with syntax tinting and optional wavy diagnostics.
 * @param {HTMLElement} target
 * @param {string} text
 * @param {Array<{ severity: "err" | "warn", msg: string, start: number, end: number }>} [issues]
 * @param {boolean} [isXml]
 */
export function renderBackdrop(target, text, issues = [], isXml = false) {
  const frag = document.createDocumentFragment();
  if (!text) {
    target.replaceChildren(document.createTextNode("\n"));
    return;
  }
  const spans = normalizeSpans(text.length, issues);
  const kinds = isXml ? null : tokenizeClasses(text);
  /** @type {Array<{ severity: "err" | "warn", title: string } | null>} */
  const marks = new Array(text.length).fill(null);
  for (const sp of spans) {
    for (let i = sp.start; i < sp.end; i++) {
      marks[i] = { severity: sp.severity, title: sp.title };
    }
  }

  let start = 0;
  while (start < text.length) {
    const tk = kinds ? kinds[start] : "";
    const mk = marks[start];
    let end = start + 1;
    while (
      end < text.length &&
      (kinds ? kinds[end] : "") === tk &&
      marks[end]?.severity === mk?.severity
    ) {
      end++;
    }
    const chunk = text.slice(start, end);
    if (!tk && !mk) {
      frag.appendChild(document.createTextNode(chunk));
    } else {
      const classes = [];
      if (tk) classes.push(tk);
      if (mk) classes.push(mk.severity === "err" ? "sq-err" : "sq-warn");
      const attrs = mk
        ? { class: classes.join(" "), title: mk.title }
        : { class: classes.join(" ") };
      frag.appendChild(lmn("span", attrs, chunk));
    }
    start = end;
  }
  if (text.endsWith("\n")) {
    frag.appendChild(document.createTextNode(" "));
  }
  target.replaceChildren(frag);
}

/**
 * Render read-only monospace code with explicit highlighting mode.
 * Wire snippets ("http", "curl", "fetch") use "plain" so digits never get JSON-tinted.
 * @param {string} text
 * @param {"json" | "xml" | "plain"} [mode]
 */
export function buildCodePre(text, mode = "json") {
  const pre = lmn("pre", { class: "code-pre" }, "");
  if (mode === "plain") {
    pre.textContent = text;
    return pre;
  }
  renderBackdrop(pre, text, [], mode === "xml");
  return pre;
}
