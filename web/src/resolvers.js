// @ts-check

/**
 * @typedef {(target: string) => Promise<string | Uint8Array> | string | Uint8Array} ResolverFn
 */

/**
 * Normalize a relative POSIX path and reject traversal or absolute paths.
 * @param {string} target
 * @returns {string}
 */
export function normalizeRelativeRef(target) {
  const trimmed = String(target || "")
    .trim()
    .replace(/\\/g, "/");
  if (!trimmed || trimmed.startsWith("/") || /^[a-zA-Z][a-zA-Z0-9+.-]*:\/\//.test(trimmed)) {
    throw new Error(`ref "${target}" must be a relative path`);
  }
  const parts = [];
  for (const seg of trimmed.split("/")) {
    if (!seg || seg === ".") continue;
    if (seg === "..") {
      if (parts.length === 0) {
        throw new Error(`ref "${target}" escapes root`);
      }
      parts.pop();
      continue;
    }
    parts.push(seg);
  }
  if (parts.length === 0) {
    throw new Error(`ref "${target}" resolves to empty path`);
  }
  return parts.join("/");
}

/**
 * Build a resolver backed by a dropped folder (FileList), Map, or plain object.
 * @param {FileList | Iterable<[string, File | string | Uint8Array]> | Record<string, File | string | Uint8Array>} entries
 * @param {{ base?: string }} [opts]
 * @returns {ResolverFn}
 */
export function createFileMapResolver(entries, opts = {}) {
  /** @type {Map<string, File | string | Uint8Array>} */
  const map = new Map();

  if (
    entries &&
    typeof (/** @type {any} */ (entries)[Symbol.iterator]) === "function" &&
    !(entries instanceof Map)
  ) {
    for (const item of /** @type {any} */ (entries)) {
      if (typeof File !== "undefined" && item instanceof File) {
        const rel = normalizeRelativeRef(/** @type {any} */ (item).webkitRelativePath || item.name);
        map.set(rel, item);
      } else if (Array.isArray(item) && item.length >= 2) {
        map.set(normalizeRelativeRef(String(item[0])), item[1]);
      }
    }
  } else if (entries instanceof Map) {
    for (const [k, v] of entries.entries()) {
      map.set(normalizeRelativeRef(k), v);
    }
  } else if (entries && typeof entries === "object") {
    for (const [k, v] of Object.entries(entries)) {
      map.set(normalizeRelativeRef(k), /** @type {any} */ (v));
    }
  }

  const basePrefix = opts.base ? normalizeRelativeRef(opts.base) : "";

  return async (target) => {
    const rel = normalizeRelativeRef(target);
    const candidates = basePrefix ? [`${basePrefix}/${rel}`, rel] : [rel];
    for (const key of candidates) {
      const entry = map.get(key);
      if (entry === undefined) continue;
      if (typeof entry === "string" || entry instanceof Uint8Array) return entry;
      if (typeof (/** @type {any} */ (entry).text) === "function") {
        return await /** @type {File} */ (entry).text();
      }
    }
    throw new Error(`missing local ref "${target}"`);
  };
}

/**
 * Build a resolver backed by a File System Access API or OPFS FileSystemDirectoryHandle.
 * @param {any} dirHandle
 * @param {{ base?: string }} [opts]
 * @returns {ResolverFn}
 */
export function createDirectoryHandleResolver(dirHandle, opts = {}) {
  const baseParts = opts.base ? normalizeRelativeRef(opts.base).split("/") : [];

  /** @param {string[]} parts */
  async function readFrom(parts) {
    let cur = dirHandle;
    for (let i = 0; i < parts.length - 1; i++) {
      cur = await cur.getDirectoryHandle(parts[i]);
    }
    const fh = await cur.getFileHandle(parts[parts.length - 1]);
    const file = await fh.getFile();
    return await file.text();
  }

  return async (target) => {
    const parts = normalizeRelativeRef(target).split("/");
    if (baseParts.length > 0) {
      try {
        return await readFrom([...baseParts, ...parts]);
      } catch {
        // Fall back to root-relative lookup.
      }
    }
    return await readFrom(parts);
  };
}

/**
 * Build a fail-closed HTTP/proxy resolver (requires allowHttp: true).
 * @param {{
 *   allowHttp?: boolean,
 *   proxyUrl?: string,
 *   headers?: Record<string, string>,
 *   fetchFn?: typeof fetch,
 * }} [opts]
 * @returns {ResolverFn}
 */
export function createFetchResolver(opts = {}) {
  const fetchFn = opts.fetchFn || globalThis.fetch;
  return async (target) => {
    if (!/^https?:\/\//i.test(target)) {
      throw new Error(`fetch resolver only handles http(s) targets, got "${target}"`);
    }
    if (!opts.allowHttp) {
      throw new Error(`remote ref "${target}" denied (set allowHttp: true)`);
    }
    if (typeof fetchFn !== "function") {
      throw new Error("fetch is not available in this environment");
    }
    const url = opts.proxyUrl ? `${opts.proxyUrl}${encodeURIComponent(target)}` : target;
    const res = await fetchFn(url, { headers: opts.headers || {} });
    if (!res.ok) {
      throw new Error(`HTTP ${res.status} resolving "${target}"`);
    }
    return await res.text();
  };
}

/**
 * Compose multiple resolvers in order; the first non-throwing match wins.
 * @param {...ResolverFn} resolvers
 * @returns {ResolverFn}
 */
export function composeResolvers(...resolvers) {
  return async (target) => {
    /** @type {unknown} */
    let lastErr = new Error(`unresolved ref "${target}"`);
    for (const fn of resolvers) {
      try {
        return await fn(target);
      } catch (err) {
        lastErr = err;
      }
    }
    throw lastErr;
  };
}
