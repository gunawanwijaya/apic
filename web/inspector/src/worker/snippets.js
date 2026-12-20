// @ts-check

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

  for (const p of parameters || []) {
    const val = paramValues?.[p.name];
    if (val === undefined || val === "") continue;
    if (p.in === "path") {
      resolvedPath = resolvedPath.replace(`{${p.name}}`, encodeURIComponent(val));
    } else if (p.in === "query") {
      qs.append(p.name, val);
    }
  }
  if (authQuery?.name && authQuery?.value) {
    qs.append(authQuery.name, authQuery.value);
  }
  const query = qs.toString();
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
    parsedUrl = new URL(fullUrl);
  } catch {
    parsedUrl = new URL("https://api.example.test/");
  }

  /** @type {Array<[string, string]>} */
  const headers = [];
  if (req.authHeader?.name && req.authHeader?.value) {
    headers.push([req.authHeader.name, req.authHeader.value]);
  }
  for (const p of req.parameters || []) {
    if (p.in === "header" && req.paramValues?.[p.name]) {
      headers.push([p.name, req.paramValues[p.name]]);
    }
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
    fetchLines.push(`  body: ${JSON.stringify(String(req.bodyText))},`);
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
