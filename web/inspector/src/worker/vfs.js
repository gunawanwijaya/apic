// @ts-check

import { normalizeRelativeRef } from "../../../src/resolvers.js";

const encoder = new TextEncoder();
const decoder = new TextDecoder("utf-8", { fatal: false });

/**
 * @typedef {{
 *   load: () => Promise<Array<[string, Uint8Array]>>,
 *   save: (path: string, bytes: Uint8Array) => Promise<void>,
 *   remove: (path: string) => Promise<void>,
 *   clear: () => Promise<void>,
 * }} StorageAdapter
 */

/**
 * Optional OPFS persistence adapter for browser Workers.
 * @param {string} [subdir]
 * @returns {StorageAdapter}
 */
export function createOPFSStorage(subdir = "apic-inspector-vfs") {
  /** @returns {Promise<any | null>} */
  async function getRoot() {
    try {
      if (!globalThis.navigator?.storage?.getDirectory) return null;
      const root = await globalThis.navigator.storage.getDirectory();
      return await root.getDirectoryHandle(subdir, { create: true });
    } catch {
      return null;
    }
  }

  /** @param {string} rel */
  function encodeKey(rel) {
    return encodeURIComponent(rel);
  }

  return {
    async load() {
      const dir = await getRoot();
      if (!dir) return [];
      /** @type {Array<[string, Uint8Array]>} */
      const out = [];
      for await (const [name, handle] of dir.entries()) {
        if (handle.kind !== "file") continue;
        try {
          const file = await handle.getFile();
          const buf = await file.arrayBuffer();
          out.push([decodeURIComponent(name), new Uint8Array(buf)]);
        } catch {
          // Ignore unreadable cache entries.
        }
      }
      return out;
    },
    async save(relPath, bytes) {
      const dir = await getRoot();
      if (!dir) return;
      const fh = await dir.getFileHandle(encodeKey(relPath), { create: true });
      const w = await fh.createWritable();
      await w.write(bytes);
      await w.close();
    },
    async remove(relPath) {
      const dir = await getRoot();
      if (!dir) return;
      try {
        await dir.removeEntry(encodeKey(relPath));
      } catch {
        // Ignore missing entries.
      }
    },
    async clear() {
      const dir = await getRoot();
      if (!dir) return;
      const names = [];
      for await (const [name] of dir.entries()) names.push(name);
      for (const name of names) {
        try {
          await dir.removeEntry(name);
        } catch {
          // Ignore missing entries.
        }
      }
    },
  };
}

/**
 * Self-contained virtual file store inside the Inspector Worker.
 * Supports lazy UTF-8 decode, explicit alias mapping, inline paste,
 * explicit skip tracking, and optional storage persistence.
 * @param {{ storage?: StorageAdapter | null, persist?: boolean }} [opts]
 */
export function createVirtualFS(opts = {}) {
  /** @type {Map<string, Uint8Array>} */
  const files = new Map();
  /** @type {Map<string, string>} */
  const aliases = new Map();
  /** @type {Set<string>} */
  const skipped = new Set();
  /** @type {StorageAdapter | null} */
  const storage = opts.storage ?? null;
  let persist = Boolean(opts.persist && storage);

  /** @param {string} target */
  function safeNorm(target) {
    try {
      return normalizeRelativeRef(target);
    } catch {
      return String(target || "")
        .trim()
        .replace(/\\/g, "/");
    }
  }

  /** @param {string} raw */
  function baseNameOf(raw) {
    const s = raw.replace(/\\/g, "/");
    const idx = s.lastIndexOf("/");
    return idx === -1 ? s : s.slice(idx + 1);
  }

  /** @param {string} raw */
  function dirNameOf(raw) {
    const s = safeNorm(raw);
    const idx = s.lastIndexOf("/");
    return idx === -1 ? "" : s.slice(0, idx);
  }

  /**
   * @param {string} relPath
   * @param {string | Uint8Array} content
   * @returns {Promise<string>}
   */
  async function put(relPath, content) {
    const norm = normalizeRelativeRef(relPath);
    const bytes = typeof content === "string" ? encoder.encode(content) : content.slice();
    files.set(norm, bytes);
    skipped.delete(norm);
    skipped.delete(relPath);
    if (persist && storage) {
      await storage.save(norm, bytes);
    }
    return norm;
  }

  /**
   * @param {Array<{ path: string, content: string | Uint8Array }>} entries
   * @returns {Promise<string[]>}
   */
  async function putMany(entries) {
    /** @type {string[]} */
    const added = [];
    for (const item of entries) {
      added.push(await put(item.path, item.content));
    }
    return added;
  }

  /** @returns {Promise<number>} */
  async function hydrateFromStorage() {
    if (!storage) return 0;
    const loaded = await storage.load();
    let count = 0;
    for (const [k, bytes] of loaded) {
      try {
        const norm = normalizeRelativeRef(k);
        files.set(norm, bytes);
        count++;
      } catch {
        // Skip invalid keys.
      }
    }
    return count;
  }

  /** @param {boolean} enabled */
  function setPersist(enabled) {
    persist = Boolean(enabled && storage);
  }

  /** @param {string} missingRef @param {string} targetKey */
  function setAlias(missingRef, targetKey) {
    const normTarget = normalizeRelativeRef(targetKey);
    if (!files.has(normTarget)) {
      throw new Error(`alias target "${normTarget}" is not loaded in workspace`);
    }
    const cleanRef = safeNorm(missingRef);
    aliases.set(missingRef, normTarget);
    aliases.set(cleanRef, normTarget);
    skipped.delete(missingRef);
    skipped.delete(cleanRef);
  }

  /** @param {string} missingRef */
  function clearAlias(missingRef) {
    aliases.delete(missingRef);
    aliases.delete(safeNorm(missingRef));
  }

  /**
   * Inline paste saved directly into the virtual FS.
   * Uses a synthetic alias when missingRef is a remote URL or non-relative key.
   * @param {string} missingRef
   * @param {string} text
   * @returns {Promise<string>}
   */
  async function putInline(missingRef, text) {
    try {
      return await put(missingRef, text);
    } catch {
      const slug =
        safeNorm(missingRef)
          .replace(/[^a-zA-Z0-9._-]+/g, "_")
          .slice(0, 80) || "ref";
      const synthetic = `_inline/${slug}`;
      await put(synthetic, text);
      aliases.set(missingRef, synthetic);
      aliases.set(safeNorm(missingRef), synthetic);
      skipped.delete(missingRef);
      skipped.delete(safeNorm(missingRef));
      return synthetic;
    }
  }

  /** @param {string} ref */
  function skipRef(ref) {
    skipped.add(ref);
    skipped.add(safeNorm(ref));
  }

  /** @param {string} ref */
  function unskipRef(ref) {
    skipped.delete(ref);
    skipped.delete(safeNorm(ref));
  }

  /** @param {string} ref */
  function isSkipped(ref) {
    return skipped.has(ref) || skipped.has(safeNorm(ref));
  }

  /**
   * Resolve a ref strictly by alias, exact normalized path, or entry baseDir.
   * Never silently guesses across unrelated directories.
   * @param {string} target
   * @param {string} [entryPath]
   * @returns {string}
   */
  function resolveText(target, entryPath = "") {
    if (isSkipped(target)) {
      throw new Error(`skipped by user: "${target}"`);
    }
    const clean = safeNorm(target);
    const aliased = aliases.get(target) ?? aliases.get(clean);
    if (aliased) {
      const bytes = files.get(aliased);
      if (bytes) return decoder.decode(bytes);
    }

    const baseDir = entryPath ? dirNameOf(entryPath) : "";
    /** @type {string[]} */
    const candidates = [];
    try {
      const norm = normalizeRelativeRef(target);
      candidates.push(norm);
      if (baseDir && !norm.startsWith(`${baseDir}/`)) {
        candidates.unshift(`${baseDir}/${norm}`);
      }
    } catch {
      // Non-relative target may only be satisfied by alias or skip.
    }

    for (const key of candidates) {
      const bytes = files.get(key);
      if (bytes) return decoder.decode(bytes);
    }
    throw new Error(`missing workspace ref "${target}"`);
  }

  /**
   * Suggest existing files with matching basenames strictly for manual alias UI.
   * @param {string} missingRef
   * @returns {string[]}
   */
  function suggestCandidates(missingRef) {
    const want = baseNameOf(missingRef).toLowerCase();
    if (!want) return [];
    /** @type {string[]} */
    const out = [];
    for (const key of files.keys()) {
      if (baseNameOf(key).toLowerCase() === want) out.push(key);
    }
    out.sort();
    return out;
  }

  /** @param {string} relPath */
  async function remove(relPath) {
    const norm = safeNorm(relPath);
    files.delete(norm);
    for (const [k, v] of aliases) {
      if (v === norm) aliases.delete(k);
    }
    if (persist && storage) {
      await storage.remove(norm);
    }
  }

  async function clear() {
    files.clear();
    aliases.clear();
    skipped.clear();
    if (persist && storage) {
      await storage.clear();
    }
  }

  async function clearStorage() {
    if (storage) await storage.clear();
  }

  /** @returns {Array<{ path: string, bytes: number }>} */
  function list() {
    const out = Array.from(files.entries()).map(([p, b]) => ({ path: p, bytes: b.byteLength }));
    out.sort((a, b) => (a.path < b.path ? -1 : a.path > b.path ? 1 : 0));
    return out;
  }

  /** @param {string} relPath */
  function has(relPath) {
    return files.has(safeNorm(relPath));
  }

  /** @param {string} relPath */
  function readText(relPath) {
    const norm = normalizeRelativeRef(relPath);
    const bytes = files.get(norm);
    if (!bytes) throw new Error(`file "${norm}" not found in workspace`);
    return decoder.decode(bytes);
  }

  return {
    put,
    putMany,
    putInline,
    hydrateFromStorage,
    setPersist,
    isPersisted: () => persist,
    setAlias,
    clearAlias,
    getAliases: () => Object.fromEntries(aliases.entries()),
    skipRef,
    unskipRef,
    isSkipped,
    getSkipped: () => Array.from(skipped).sort(),
    resolveText,
    suggestCandidates,
    remove,
    clear,
    clearStorage,
    list,
    has,
    readText,
  };
}
