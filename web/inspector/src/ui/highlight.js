// @ts-check

import { lmn } from "lmnop/lmn";

const JSON_TOKEN_RE =
  /("(?:\\.|[^"\\])*")(\s*:)?|\b(true|false|null)\b|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/g;

const JS_TOKEN_RE =
  /("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|`(?:\\.|[^`\\])*`)(\s*:)?|\b(const|let|var|await|async|return|fetch|JSON|stringify)\b|\b(true|false|null|undefined)\b|\b([A-Za-z_$][\w$]*)(\s*:)|\b-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?\b/g;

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

/** @param {string[]} kinds @param {number} from @param {number} to @param {string} cls */
function paintRange(kinds, from, to, cls) {
  for (let i = from; i < to; i++) kinds[i] = cls;
}

/**
 * Classify each character index inside a JSON string with a token class.
 * @param {string} text
 * @returns {string[]}
 */
function tokenizeJsonClasses(text) {
  /** @type {string[]} */
  const kinds = new Array(text.length).fill("");
  JSON_TOKEN_RE.lastIndex = 0;
  let m = JSON_TOKEN_RE.exec(text);
  while (m !== null) {
    if (m[1]) {
      paintRange(kinds, m.index, m.index + m[1].length, m[2] ? "tk-key" : "tk-str");
    } else if (m[3]) {
      paintRange(kinds, m.index, m.index + m[0].length, m[3] === "null" ? "tk-null" : "tk-bool");
    } else {
      paintRange(kinds, m.index, m.index + m[0].length, "tk-num");
    }
    m = JSON_TOKEN_RE.exec(text);
  }
  return kinds;
}

/**
 * Single-pass XML tokenizer for tags, attributes, quoted values, and comments/CDATA.
 * @param {string} text
 * @returns {string[]}
 */
function tokenizeXmlClasses(text) {
  /** @type {string[]} */
  const kinds = new Array(text.length).fill("");
  const len = text.length;
  let i = 0;

  while (i < len) {
    if (text[i] !== "<") {
      i++;
      continue;
    }
    if (text.startsWith("<!--", i)) {
      const end = text.indexOf("-->", i + 4);
      const stop = end === -1 ? len : end + 3;
      paintRange(kinds, i, stop, "tk-cmt");
      i = stop;
      continue;
    }
    if (text.startsWith("<![CDATA[", i)) {
      const end = text.indexOf("]]>", i + 9);
      const stop = end === -1 ? len : end + 3;
      paintRange(kinds, i, stop, "tk-cmt");
      i = stop;
      continue;
    }
    if (text.startsWith("<?", i)) {
      const end = text.indexOf("?>", i + 2);
      const stop = end === -1 ? len : end + 2;
      paintRange(kinds, i, stop, "tk-cmt");
      i = stop;
      continue;
    }

    const openEnd = text[i + 1] === "/" ? i + 2 : i + 1;
    paintRange(kinds, i, Math.min(len, openEnd), "tk-punct");
    i = openEnd;

    const nameStart = i;
    while (i < len && /[\w:.-]/.test(text[i])) i++;
    if (i > nameStart) paintRange(kinds, nameStart, i, "tk-tag");

    while (i < len && text[i] !== ">") {
      if (/\s/.test(text[i])) {
        i++;
        continue;
      }
      if (text[i] === "/" && text[i + 1] === ">") {
        paintRange(kinds, i, i + 2, "tk-punct");
        i += 2;
        break;
      }
      if (text[i] === '"' || text[i] === "'") {
        const q = text[i];
        const s = i++;
        while (i < len && text[i] !== q) i++;
        if (i < len) i++;
        paintRange(kinds, s, i, "tk-str");
        continue;
      }
      if (text[i] === "=") {
        paintRange(kinds, i, i + 1, "tk-punct");
        i++;
        continue;
      }
      const attrStart = i;
      while (i < len && /[\w:.-]/.test(text[i])) i++;
      if (i > attrStart) {
        paintRange(kinds, attrStart, i, "tk-attr");
      } else {
        i++;
      }
    }
    if (i < len && text[i] === ">") {
      paintRange(kinds, i, i + 1, "tk-punct");
      i++;
    }
  }
  return kinds;
}

/**
 * Lightweight JS tokenizer for FETCH snippets.
 * @param {string} text
 * @returns {string[]}
 */
function tokenizeJsClasses(text) {
  /** @type {string[]} */
  const kinds = new Array(text.length).fill("");
  JS_TOKEN_RE.lastIndex = 0;
  let m = JS_TOKEN_RE.exec(text);
  while (m !== null) {
    if (m[1]) {
      paintRange(kinds, m.index, m.index + m[1].length, m[2] ? "tk-key" : "tk-str");
    } else if (m[3]) {
      paintRange(kinds, m.index, m.index + m[3].length, "tk-kw");
    } else if (m[4]) {
      paintRange(kinds, m.index, m.index + m[4].length, m[4] === "null" ? "tk-null" : "tk-bool");
    } else if (m[5]) {
      paintRange(kinds, m.index, m.index + m[5].length, "tk-key");
    } else {
      paintRange(kinds, m.index, m.index + m[0].length, "tk-num");
    }
    m = JS_TOKEN_RE.exec(text);
  }
  return kinds;
}

/**
 * Render token-classified runs + optional diagnostic squiggles into a DocumentFragment.
 * @param {string} text
 * @param {string[] | null} kinds
 * @param {Array<{ severity: "err" | "warn", msg: string, start: number, end: number }>} [issues]
 */
function buildHighlightedFragment(text, kinds, issues = []) {
  const frag = document.createDocumentFragment();
  const spans = normalizeSpans(text.length, issues);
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
  return frag;
}

/**
 * Render safe DOM nodes with JSON or XML syntax tinting and optional wavy diagnostics.
 * @param {HTMLElement} target
 * @param {string} text
 * @param {Array<{ severity: "err" | "warn", msg: string, start: number, end: number }>} [issues]
 * @param {boolean} [isXml]
 */
export function renderBackdrop(target, text, issues = [], isXml = false) {
  if (!text) {
    target.replaceChildren(document.createTextNode("\n"));
    return;
  }
  const kinds = isXml ? tokenizeXmlClasses(text) : tokenizeJsonClasses(text);
  const frag = buildHighlightedFragment(text, kinds, issues);
  if (text.endsWith("\n")) {
    frag.appendChild(document.createTextNode(" "));
  }
  target.replaceChildren(frag);
}

/**
 * Render HTTP/1.1 wire snippet: request line + headers cleanly tinted, body tinted as JSON or XML.
 * @param {HTMLElement} target
 * @param {string} text
 */
function renderHttpSnippet(target, text) {
  const frag = document.createDocumentFragment();
  const splitIdx = text.indexOf("\n\n");
  const headText = splitIdx === -1 ? text : text.slice(0, splitIdx);
  const bodyText = splitIdx === -1 ? "" : text.slice(splitIdx + 2);
  const lines = headText.split("\n");

  lines.forEach((line, idx) => {
    if (idx > 0) frag.appendChild(document.createTextNode("\n"));
    if (idx === 0) {
      const m = line.match(/^(\S+)(\s+)(\S+)(\s+)(HTTP\/\S+)$/);
      if (m) {
        const low = m[1].toLowerCase();
        const mCls = ["get", "post", "put", "patch", "delete"].includes(low)
          ? `b-${low}`
          : "b-custom";
        frag.appendChild(lmn("span", { class: `badge wire-method ${mCls}` }, m[1]));
        frag.appendChild(document.createTextNode(m[2]));
        frag.appendChild(lmn("span", { class: "tk-path" }, m[3]));
        frag.appendChild(document.createTextNode(m[4]));
        frag.appendChild(lmn("span", { class: "tk-cmt" }, m[5]));
        return;
      }
    }
    const colon = line.indexOf(":");
    if (colon > 0) {
      frag.appendChild(lmn("span", { class: "tk-key" }, line.slice(0, colon)));
      frag.appendChild(lmn("span", { class: "tk-punct" }, ":"));
      frag.appendChild(document.createTextNode(line.slice(colon + 1)));
      return;
    }
    frag.appendChild(document.createTextNode(line));
  });

  if (bodyText) {
    frag.appendChild(document.createTextNode("\n\n"));
    const bodyIsXml = bodyText.trimStart().startsWith("<");
    const kinds = bodyIsXml ? tokenizeXmlClasses(bodyText) : tokenizeJsonClasses(bodyText);
    frag.appendChild(buildHighlightedFragment(bodyText, kinds));
  }
  target.replaceChildren(frag);
}

/**
 * Lossless CURL tokenizer: highlights command, HTTP verb, flags, headers, continuations,
 * and embedded JSON/XML --data-raw payloads without dropping or mutating characters.
 * @param {string} text
 * @returns {string[]}
 */
function tokenizeCurlClasses(text) {
  /** @type {string[]} */
  const kinds = new Array(text.length).fill("");
  const dataMarker = "--data-raw '";
  const dataIdx = text.indexOf(dataMarker);
  const headEnd = dataIdx === -1 ? text.length : dataIdx;
  const head = text.slice(0, headEnd);

  const cmdMatch = head.match(/^curl\b/);
  if (cmdMatch) paintRange(kinds, 0, cmdMatch[0].length, "tk-kw");

  const methodRe = /(-X)(\s+)([A-Z][A-Z0-9_-]*)/g;
  let m = methodRe.exec(head);
  while (m !== null) {
    paintRange(kinds, m.index, m.index + m[1].length, "tk-attr");
    const verbStart = m.index + m[1].length + m[2].length;
    paintRange(kinds, verbStart, verbStart + m[3].length, "tk-kw");
    m = methodRe.exec(head);
  }

  const hdrRe = /(-H)(\s+)(')((?:[^']|'\\'')*)(')/g;
  m = hdrRe.exec(head);
  while (m !== null) {
    paintRange(kinds, m.index, m.index + m[1].length, "tk-attr");
    const qStart = m.index + m[1].length + m[2].length;
    const valStart = qStart + 1;
    const valEnd = valStart + m[4].length;
    paintRange(kinds, qStart, qStart + 1, "tk-punct");
    const colon = m[4].indexOf(":");
    if (colon > 0) {
      paintRange(kinds, valStart, valStart + colon, "tk-key");
      paintRange(kinds, valStart + colon, valStart + colon + 1, "tk-punct");
      paintRange(kinds, valStart + colon + 1, valEnd, "tk-str");
    } else {
      paintRange(kinds, valStart, valEnd, "tk-str");
    }
    paintRange(kinds, valEnd, valEnd + 1, "tk-punct");
    m = hdrRe.exec(head);
  }

  // Highlight URL single-quoted argument(s) not already painted
  const urlRe = /'((?:[^']|'\\'')*)'/g;
  m = urlRe.exec(head);
  while (m !== null) {
    if (!kinds[m.index]) {
      paintRange(kinds, m.index, m.index + 1, "tk-punct");
      paintRange(kinds, m.index + 1, m.index + 1 + m[1].length, "tk-str");
      paintRange(kinds, m.index + m[0].length - 1, m.index + m[0].length, "tk-punct");
    }
    m = urlRe.exec(head);
  }

  // Highlight line continuations `\`
  const contRe = /\\(?=\n|$)/g;
  m = contRe.exec(head);
  while (m !== null) {
    if (!kinds[m.index]) paintRange(kinds, m.index, m.index + 1, "tk-punct");
    m = contRe.exec(head);
  }

  if (dataIdx !== -1) {
    paintRange(kinds, dataIdx, dataIdx + 10, "tk-attr");
    const openQuote = dataIdx + 11;
    paintRange(kinds, openQuote, openQuote + 1, "tk-punct");
    const closeQuote = text.lastIndexOf("'");
    const bodyStart = openQuote + 1;
    const bodyEnd = closeQuote > bodyStart ? closeQuote : text.length;
    if (closeQuote > bodyStart) {
      paintRange(kinds, closeQuote, closeQuote + 1, "tk-punct");
    }
    const body = text.slice(bodyStart, bodyEnd);
    const bodyKinds = body.trimStart().startsWith("<")
      ? tokenizeXmlClasses(body)
      : tokenizeJsonClasses(body);
    for (let i = 0; i < bodyKinds.length; i++) {
      if (bodyKinds[i]) kinds[bodyStart + i] = bodyKinds[i];
    }
  }

  return kinds;
}

/**
 * Overlay XML/JSON token classes inside JS fetch `body: \`...\`` template literals,
 * matching HTTP and cURL embedded payload highlighting without mutating characters.
 * @param {string} text
 * @param {string[]} kinds
 * @returns {string[]}
 */
function paintJsBodyPayload(text, kinds) {
  const m = /\bbody:\s*`/.exec(text);
  if (!m) return kinds;
  const openTick = m.index + m[0].length - 1;
  let closeTick = -1;
  for (let i = openTick + 1; i < text.length; i++) {
    if (text[i] === "\\") {
      i++;
      continue;
    }
    if (text[i] === "`") {
      closeTick = i;
      break;
    }
  }
  const bodyStart = openTick + 1;
  const bodyEnd = closeTick > bodyStart ? closeTick : text.length;
  if (bodyEnd <= bodyStart) return kinds;
  const body = text.slice(bodyStart, bodyEnd);
  const lead = body.trimStart();
  if (!lead.startsWith("<") && !lead.startsWith("{") && !lead.startsWith("[")) return kinds;
  paintRange(kinds, openTick, openTick + 1, "tk-punct");
  if (closeTick > bodyStart) paintRange(kinds, closeTick, closeTick + 1, "tk-punct");
  const bodyKinds = lead.startsWith("<") ? tokenizeXmlClasses(body) : tokenizeJsonClasses(body);
  for (let i = 0; i < bodyKinds.length; i++) {
    kinds[bodyStart + i] = bodyKinds[i];
  }
  return kinds;
}

/**
 * Render read-only monospace code with explicit highlighting mode.
 * @param {string} text
 * @param {"json" | "xml" | "http" | "curl" | "js" | "plain"} [mode]
 */
export function buildCodePre(text, mode = "json") {
  const pre = lmn("pre", { class: "code-pre" }, "");
  if (!text || mode === "plain") {
    pre.textContent = text;
    return pre;
  }
  if (mode === "http") {
    renderHttpSnippet(pre, text);
    return pre;
  }
  if (mode === "curl") {
    pre.replaceChildren(buildHighlightedFragment(text, tokenizeCurlClasses(text)));
    return pre;
  }
  if (mode === "js") {
    pre.replaceChildren(
      buildHighlightedFragment(text, paintJsBodyPayload(text, tokenizeJsClasses(text))),
    );
    return pre;
  }
  renderBackdrop(pre, text, [], mode === "xml");
  return pre;
}
