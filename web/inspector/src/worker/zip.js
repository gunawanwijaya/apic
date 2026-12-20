// @ts-check

import { normalizeRelativeRef } from "../../../src/resolvers.js";

export const DEFAULT_MAX_ZIP_FILES = 512;
export const DEFAULT_MAX_ZIP_FILE_BYTES = 32 * 1024 * 1024;
export const DEFAULT_MAX_ZIP_TOTAL_BYTES = 128 * 1024 * 1024;

const SIG_LOCAL = 0x04034b50;
const SIG_CD = 0x02014b50;
const SIG_EOCD = 0x06054b50;
const FLAG_ENCRYPTED = 0x0001;
const FLAG_UTF8 = 0x0800;
const METHOD_STORE = 0;
const METHOD_DEFLATE = 8;
const S_IFMT = 0o170000;
const S_IFLNK = 0o120000;

/** @type {Uint32Array | null} */
let crcTable = null;

/** @returns {Uint32Array} */
function getCrcTable() {
  if (crcTable) return crcTable;
  const table = new Uint32Array(256);
  for (let i = 0; i < 256; i++) {
    let c = i;
    for (let j = 0; j < 8; j++) {
      c = (c & 1) !== 0 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    }
    table[i] = c >>> 0;
  }
  crcTable = table;
  return table;
}

/**
 * @param {Uint8Array} bytes
 * @returns {number}
 */
export function crc32(bytes) {
  const table = getCrcTable();
  let c = 0xffffffff;
  for (let i = 0; i < bytes.byteLength; i++) {
    c = table[(c ^ bytes[i]) & 0xff] ^ (c >>> 8);
  }
  return (c ^ 0xffffffff) >>> 0;
}

/**
 * @param {Uint8Array} bytes
 * @param {DataView} dv
 * @returns {number}
 */
function findEOCD(bytes, dv) {
  const minPos = Math.max(0, bytes.byteLength - 65557);
  for (let i = bytes.byteLength - 22; i >= minPos; i--) {
    if (dv.getUint32(i, true) === SIG_EOCD) return i;
  }
  throw new Error("zip: missing end-of-central-directory record");
}

/**
 * @param {string} raw
 * @returns {boolean}
 */
function isJunkEntry(raw) {
  const norm = raw.replace(/\\/g, "/").replace(/^\.\//, "");
  return (
    norm === "" ||
    norm.startsWith("__MACOSX/") ||
    norm === ".DS_Store" ||
    norm.endsWith("/.DS_Store")
  );
}

/**
 * @param {Uint8Array} slice
 * @param {number} maxEntryBytes
 * @param {number} maxTotalBytes
 * @param {number} totalSoFar
 * @returns {Promise<Uint8Array>}
 */
async function inflateBounded(slice, maxEntryBytes, maxTotalBytes, totalSoFar) {
  if (typeof DecompressionStream !== "function") {
    throw new Error("zip: DecompressionStream('deflate-raw') is not available");
  }
  const owned = new Uint8Array(slice.byteLength);
  owned.set(slice);
  const stream = new Blob([owned]).stream().pipeThrough(new DecompressionStream("deflate-raw"));
  const reader = stream.getReader();
  /** @type {Uint8Array[]} */
  const chunks = [];
  let entryBytes = 0;

  try {
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      entryBytes += value.byteLength;
      if (entryBytes > maxEntryBytes) {
        await reader.cancel();
        throw new Error(`zip: inflated entry exceeds ${maxEntryBytes} bytes`);
      }
      if (totalSoFar + entryBytes > maxTotalBytes) {
        await reader.cancel();
        throw new Error(`zip: total extracted bytes exceed ${maxTotalBytes}`);
      }
      chunks.push(value);
    }
  } finally {
    reader.releaseLock();
  }

  const out = new Uint8Array(entryBytes);
  let offset = 0;
  for (const ch of chunks) {
    out.set(ch, offset);
    offset += ch.byteLength;
  }
  return out;
}

/**
 * Extract a ZIP archive safely using native Web Streams (STORE + DEFLATE only).
 * @param {ArrayBuffer | Uint8Array} input
 * @param {{
 *   maxFiles?: number,
 *   maxFileBytes?: number,
 *   maxTotalBytes?: number,
 *   stripCommonRoot?: boolean,
 * }} [opts]
 * @returns {Promise<Array<{ path: string, bytes: Uint8Array }>>}
 */
export async function unpackZip(input, opts = {}) {
  const maxFiles = opts.maxFiles ?? DEFAULT_MAX_ZIP_FILES;
  const maxFileBytes = opts.maxFileBytes ?? DEFAULT_MAX_ZIP_FILE_BYTES;
  const maxTotalBytes = opts.maxTotalBytes ?? DEFAULT_MAX_ZIP_TOTAL_BYTES;
  const stripCommonRoot = opts.stripCommonRoot ?? true;

  const bytes = input instanceof Uint8Array ? input : new Uint8Array(input);
  if (bytes.byteLength < 22) {
    throw new Error("zip: archive too small");
  }
  const dv = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  const eocdPos = findEOCD(bytes, dv);

  const diskNo = dv.getUint16(eocdPos + 4, true);
  const cdDiskNo = dv.getUint16(eocdPos + 6, true);
  const entriesOnDisk = dv.getUint16(eocdPos + 8, true);
  const totalEntries = dv.getUint16(eocdPos + 10, true);
  const cdSize = dv.getUint32(eocdPos + 12, true);
  const cdOffset = dv.getUint32(eocdPos + 16, true);

  if (diskNo !== 0 || cdDiskNo !== 0 || entriesOnDisk !== totalEntries) {
    throw new Error("zip: multi-disk archives are not supported");
  }
  if (totalEntries === 0xffff || cdSize === 0xffffffff || cdOffset === 0xffffffff) {
    throw new Error("zip: Zip64 archives are not supported");
  }
  if (totalEntries > maxFiles) {
    throw new Error(`zip: too many entries (${totalEntries} > ${maxFiles})`);
  }
  if (cdOffset + cdSize > eocdPos) {
    throw new Error("zip: central directory extends past EOCD");
  }

  const utf8Fatal = new TextDecoder("utf-8", { fatal: true });
  const utf8Loose = new TextDecoder("utf-8");

  /** @type {Array<{ rawName: string, method: number, expectedCrc: number, compSize: number, uncompSize: number, localOffset: number }>} */
  const rawEntries = [];
  let cursor = cdOffset;

  for (let i = 0; i < totalEntries; i++) {
    if (cursor + 46 > bytes.byteLength || dv.getUint32(cursor, true) !== SIG_CD) {
      throw new Error(`zip: corrupt central directory header at entry ${i}`);
    }
    const flags = dv.getUint16(cursor + 8, true);
    const method = dv.getUint16(cursor + 10, true);
    const expectedCrc = dv.getUint32(cursor + 16, true);
    const compSize = dv.getUint32(cursor + 20, true);
    const uncompSize = dv.getUint32(cursor + 24, true);
    const nameLen = dv.getUint16(cursor + 28, true);
    const extraLen = dv.getUint16(cursor + 30, true);
    const commentLen = dv.getUint16(cursor + 32, true);
    const extAttrs = dv.getUint32(cursor + 38, true);
    const localOffset = dv.getUint32(cursor + 42, true);

    const nextCursor = cursor + 46 + nameLen + extraLen + commentLen;
    if (nextCursor > bytes.byteLength) {
      throw new Error(`zip: truncated central directory entry ${i}`);
    }
    const nameBytes = bytes.subarray(cursor + 46, cursor + 46 + nameLen);
    const rawName =
      (flags & FLAG_UTF8) !== 0 ? utf8Fatal.decode(nameBytes) : utf8Loose.decode(nameBytes);
    cursor = nextCursor;

    if (isJunkEntry(rawName)) continue;
    if ((flags & FLAG_ENCRYPTED) !== 0) {
      throw new Error(`zip: encrypted entry "${rawName}" is not supported`);
    }
    if (compSize === 0xffffffff || uncompSize === 0xffffffff || localOffset === 0xffffffff) {
      throw new Error(`zip: Zip64 entry "${rawName}" is not supported`);
    }
    const unixMode = extAttrs >>> 16;
    if ((unixMode & S_IFMT) === S_IFLNK) {
      throw new Error(`zip: symlink entry "${rawName}" is rejected`);
    }
    const slashName = rawName.replace(/\\/g, "/");
    if (/^[a-zA-Z]:/.test(slashName)) {
      throw new Error(`zip: entry "${rawName}" escapes destination`);
    }
    if (slashName.endsWith("/")) {
      normalizeRelativeRef(slashName);
      continue;
    }
    if (uncompSize > maxFileBytes) {
      throw new Error(`zip: entry "${rawName}" exceeds ${maxFileBytes} bytes`);
    }
    if (method !== METHOD_STORE && method !== METHOD_DEFLATE) {
      throw new Error(`zip: unsupported compression method ${method} for "${rawName}"`);
    }
    rawEntries.push({
      rawName: slashName,
      method,
      expectedCrc,
      compSize,
      uncompSize,
      localOffset,
    });
  }

  let commonPrefix = "";
  if (stripCommonRoot && rawEntries.length > 0) {
    const normalizedFirst = rawEntries.map((e) => normalizeRelativeRef(e.rawName));
    const firstParts = normalizedFirst[0].split("/");
    if (firstParts.length > 1) {
      const candidate = `${firstParts[0]}/`;
      if (normalizedFirst.every((p) => p.startsWith(candidate))) {
        commonPrefix = candidate;
      }
    }
  }

  /** @type {Set<string>} */
  const seen = new Set();
  /** @type {Array<{ path: string, bytes: Uint8Array }>} */
  const out = [];
  let totalBytes = 0;

  for (const e of rawEntries) {
    let relPath = normalizeRelativeRef(e.rawName);
    if (commonPrefix && relPath.startsWith(commonPrefix)) {
      relPath = normalizeRelativeRef(relPath.slice(commonPrefix.length));
    }
    if (seen.has(relPath)) {
      throw new Error(`zip: duplicate entry "${relPath}"`);
    }
    seen.add(relPath);

    if (e.localOffset + 30 > bytes.byteLength || e.localOffset >= cdOffset) {
      throw new Error(`zip: invalid local header offset for "${e.rawName}"`);
    }
    if (dv.getUint32(e.localOffset, true) !== SIG_LOCAL) {
      throw new Error(`zip: bad local header signature for "${e.rawName}"`);
    }
    const localFlags = dv.getUint16(e.localOffset + 6, true);
    if ((localFlags & FLAG_ENCRYPTED) !== 0) {
      throw new Error(`zip: encrypted entry "${e.rawName}" is not supported`);
    }
    const localNameLen = dv.getUint16(e.localOffset + 26, true);
    const localExtraLen = dv.getUint16(e.localOffset + 28, true);
    const dataStart = e.localOffset + 30 + localNameLen + localExtraLen;
    const dataEnd = dataStart + e.compSize;
    if (dataEnd > cdOffset || dataEnd > bytes.byteLength) {
      throw new Error(`zip: entry "${e.rawName}" payload overflows archive`);
    }
    const slice = bytes.subarray(dataStart, dataEnd);
    /** @type {Uint8Array} */
    let data;
    if (e.method === METHOD_STORE) {
      if (e.compSize !== e.uncompSize) {
        throw new Error(`zip: stored size mismatch for "${e.rawName}"`);
      }
      if (totalBytes + slice.byteLength > maxTotalBytes) {
        throw new Error(`zip: total extracted bytes exceed ${maxTotalBytes}`);
      }
      data = slice.slice();
    } else {
      data = await inflateBounded(slice, maxFileBytes, maxTotalBytes, totalBytes);
    }
    if (crc32(data) !== e.expectedCrc) {
      throw new Error(`zip: CRC-32 mismatch for "${e.rawName}"`);
    }
    totalBytes += data.byteLength;
    out.push({ path: relPath, bytes: data });
  }

  out.sort((a, b) => (a.path < b.path ? -1 : a.path > b.path ? 1 : 0));
  return out;
}
