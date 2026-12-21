// @ts-check

import { parseJsonWithSpans } from "./json_span.js";

const MAX_SAFE_BIGINT = 9007199254740991n;
const MIN_SAFE_BIGINT = -9007199254740991n;

/**
 * Return true if a JSON AST contains any >53-bit integer or duplicate key
 * that would lose fidelity under JS literal / JSON.stringify evaluation.
 * @param {import("./json_span.js").JsonAstNode} node
 * @returns {boolean}
 */
function hasUnsafeJsJsonLiteral(node) {
  if (node.kind === "number") {
    if (node.isInt && node.intVal !== null) {
      return node.intVal > MAX_SAFE_BIGINT || node.intVal < MIN_SAFE_BIGINT;
    }
    return false;
  }
  if (node.kind === "array") {
    return node.items.some(hasUnsafeJsJsonLiteral);
  }
  if (node.kind === "object") {
    if (node.dupes.length > 0) return true;
    for (const entry of node.props.values()) {
      if (hasUnsafeJsJsonLiteral(entry.value)) return true;
    }
  }
  return false;
}

/** @param {string} str */
function escapeTemplateLiteral(str) {
  return str.replace(/\\/g, "\\\\").replace(/`/g, "\\`").replace(/\$\{/g, "\\${");
}

/**
 * Format fetch() body: pretty JSON.stringify({...}) for safe-int JSON,
 * or a readable multi-line template literal for >53-bit integers, XML, or invalid drafts.
 * @param {string} bodyText
 * @param {string} [contentType]
 */
function formatFetchBodyLine(bodyText, contentType = "") {
  const raw = String(bodyText);
  if (!/\bxml\b/i.test(contentType)) {
    const parsed = parseJsonWithSpans(raw);
    if (!parsed.error && parsed.value && !hasUnsafeJsJsonLiteral(parsed.value)) {
      const pretty = JSON.stringify(JSON.parse(raw), null, 2).replace(/\n/g, "\n  ");
      return `  body: JSON.stringify(${pretty}),`;
    }
  }
  return `  body: \`${escapeTemplateLiteral(raw)}\`,`;
}

/**
 * POSIX single-quote escaping preserving raw UTF-8 strings verbatim.
 * @param {string} str
 * @returns {string}
 */
export function shellQuote(str) {
  return `'${String(str).replace(/'/g, `'\\''`)}'`;
}

/**
 * Build target URL with substituted path params, query params, and optional apiKey query auth.
 * @param {string} serverUrl
 * @param {string} pathTemplate
 * @param {any[]} parameters
 * @param {Record<string, string>} paramValues
 * @param {{ name: string, value: string } | null} [authQuery]
 * @returns {string}
 */
export function buildRequestUrl(
  serverUrl,
  pathTemplate,
  parameters,
  paramValues,
  authQuery = null,
) {
  const base = (serverUrl || "https://api.example.test").replace(/\/$/, "");
  let resolvedPath = pathTemplate || "/";
  const qs = new URLSearchParams();
  /** @type {string[]} */
  const rawQueryParts = [];

  for (const p of parameters || []) {
    const val = paramValues?.[p.name];
    if (val === undefined || val === "") continue;
    if (p.in === "path") {
      resolvedPath = resolvedPath.replace(`{${p.name}}`, encodeURIComponent(val));
    } else if (p.in === "query") {
      qs.append(p.name, val);
    } else if (p.in === "querystring") {
      const trimmed = val.replace(/^\?+/, "");
      if (trimmed) rawQueryParts.push(trimmed);
    }
  }
  if (authQuery?.name && authQuery?.value) {
    qs.append(authQuery.name, authQuery.value);
  }
  const qsStr = qs.toString();
  if (qsStr) rawQueryParts.push(qsStr);
  const query = rawQueryParts.join("&");
  return `${base}${resolvedPath}${query ? `?${query}` : ""}`;
}

/**
 * Emit raw-string HTTP/1.1, curl, and fetch snippets without re-parsing JSON
 * (so >53-bit integers like 9999999999999999 are preserved character-for-character).
 * @param {{
 *   method: string,
 *   serverUrl: string,
 *   path: string,
 *   parameters?: any[],
 *   paramValues?: Record<string, string>,
 *   authHeader?: { name: string, value: string } | null,
 *   authQuery?: { name: string, value: string } | null,
 *   authCookie?: { name: string, value: string } | null,
 *   contentType?: string,
 *   bodyText?: string,
 * }} req
 */
export function formatWireSnippets(req) {
  const method = String(req.method || "GET").toUpperCase();
  const fullUrl = buildRequestUrl(
    req.serverUrl,
    req.path,
    req.parameters || [],
    req.paramValues || {},
    req.authQuery ?? null,
  );
  let parsedUrl;
  try {
    parsedUrl = fullUrl.startsWith("/")
      ? new URL(fullUrl, "https://api.example.test")
      : new URL(fullUrl);
  } catch {
    parsedUrl = new URL("https://api.example.test/");
  }

  /** @type {Array<[string, string]>} */
  const headers = [];
  if (req.authHeader?.name && req.authHeader?.value) {
    headers.push([req.authHeader.name, req.authHeader.value]);
  }
  /** @type {string[]} */
  const cookies = [];
  if (req.authCookie?.name && req.authCookie?.value) {
    cookies.push(`${req.authCookie.name}=${req.authCookie.value}`);
  }
  for (const p of req.parameters || []) {
    const val = req.paramValues?.[p.name];
    if (!val) continue;
    if (p.in === "header") {
      headers.push([p.name, val]);
    } else if (p.in === "cookie") {
      cookies.push(`${p.name}=${val}`);
    }
  }
  if (cookies.length > 0) {
    headers.push(["Cookie", cookies.join("; ")]);
  }
  const hasBody = method !== "GET" && method !== "HEAD" && Boolean(req.bodyText);
  if (hasBody && req.contentType) {
    headers.push(["Content-Type", req.contentType]);
  }

  const httpLines = [
    `${method} ${parsedUrl.pathname}${parsedUrl.search} HTTP/1.1`,
    `Host: ${parsedUrl.host}`,
    ...headers.map(([k, v]) => `${k}: ${v}`),
  ];
  if (hasBody) {
    httpLines.push("", String(req.bodyText));
  }

  const curlParts = [`curl -X ${method} ${shellQuote(fullUrl)}`];
  for (const [k, v] of headers) {
    curlParts.push(`  -H ${shellQuote(`${k}: ${v}`)}`);
  }
  if (hasBody) {
    curlParts.push(`  --data-raw ${shellQuote(String(req.bodyText))}`);
  }

  /** @type {Record<string, string>} */
  const headerObj = {};
  for (const [k, v] of headers) headerObj[k] = v;
  const fetchLines = [
    `const res = await fetch(${JSON.stringify(fullUrl)}, {`,
    `  method: ${JSON.stringify(method)},`,
  ];
  if (headers.length > 0) {
    fetchLines.push(`  headers: ${JSON.stringify(headerObj, null, 2).replace(/\n/g, "\n  ")},`);
  }
  if (hasBody) {
    fetchLines.push(formatFetchBodyLine(String(req.bodyText), req.contentType));
  }
  fetchLines.push("});");

  return {
    http: httpLines.join("\n"),
    curl: curlParts.join(" \\\n"),
    fetch: fetchLines.join("\n"),
  };
}

/**
 * Emit exact copyable apic CLI commands matching the active Inspector options.
 * @param {{
 *   entryPath?: string,
 *   target?: string,
 *   partial?: boolean,
 *   methods?: string[],
 *   components?: string,
 *   hasExternalRefs?: boolean,
 * }} opts
 */
export function formatApicCLI(opts) {
  const inFile = opts.entryPath || "spec.yaml";
  const target = opts.target || "3.2";
  const convertArgs = [
    "apic convert",
    `-to openapi@${target}`,
    `-in ${shellQuote(inFile)}`,
    "-out normalized.json",
  ];
  if (opts.hasExternalRefs) convertArgs.push("-resolver ./examples/resolver/resolve.sh");
  if (opts.partial) convertArgs.push("-partial", "-graph dag.json");

  const genArgs = ["apic generate", "-in normalized.json", "-out apic_gen.go", "-pkg sdk"];
  if (opts.components) genArgs.push(`-components ${opts.components}`);
  if (opts.methods && opts.methods.length > 0) {
    genArgs.push(`-methods ${shellQuote(opts.methods.join(","))}`);
  }

  return {
    convert: convertArgs.join(" "),
    generate: genArgs.join(" "),
  };
}
