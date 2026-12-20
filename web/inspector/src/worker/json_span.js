// @ts-check

/**
 * @typedef {| { kind: "object", start: number, end: number, props: Map<string, { key: string, keyStart: number, keyEnd: number, value: JsonAstNode }>, dupes: Array<{ key: string, keyStart: number, keyEnd: number }> }
 *   | { kind: "array", start: number, end: number, items: JsonAstNode[] }
 *   | { kind: "string", start: number, end: number, value: string }
 *   | { kind: "number", start: number, end: number, raw: string, isInt: boolean, intVal: bigint | null, numVal: number }
 *   | { kind: "boolean", start: number, end: number, value: boolean }
 *   | { kind: "null", start: number, end: number }} JsonAstNode
 */

const MAX_DEPTH = 128;

/**
 * Parse JSON while preserving exact UTF-16 character spans and arbitrary-precision
 * integer literals so validation squiggles and >53-bit integer checks never drift.
 * @param {string} text
 * @returns {{ value: JsonAstNode | null, error: { start: number, end: number, message: string } | null }}
 */
export function parseJsonWithSpans(text) {
  let pos = 0;
  const len = text.length;

  /** @param {string} message @param {number} [start] @param {number} [end] */
  function fail(message, start = pos, end = Math.min(len, pos + 1)) {
    const err = new Error(message);
    /** @type {any} */ (err).span = { start, end: Math.max(start, end) };
    return err;
  }

  function skipWs() {
    while (pos < len) {
      const ch = text.charCodeAt(pos);
      if (ch === 32 || ch === 9 || ch === 10 || ch === 13) pos++;
      else break;
    }
  }

  /** @returns {{ start: number, end: number, value: string }} */
  function parseString() {
    const start = pos;
    if (text[pos] !== '"') throw fail('Expected string starting with "', start);
    pos++;
    let out = "";
    while (pos < len) {
      const ch = text.charCodeAt(pos);
      if (ch === 34) {
        pos++;
        return { start, end: pos, value: out };
      }
      if (ch < 0x20) {
        throw fail("Unescaped control character in string", pos, pos + 1);
      }
      if (ch === 92) {
        pos++;
        if (pos >= len) throw fail("Unterminated escape sequence", start, pos);
        const esc = text[pos++];
        switch (esc) {
          case '"':
            out += '"';
            break;
          case "\\":
            out += "\\";
            break;
          case "/":
            out += "/";
            break;
          case "b":
            out += "\b";
            break;
          case "f":
            out += "\f";
            break;
          case "n":
            out += "\n";
            break;
          case "r":
            out += "\r";
            break;
          case "t":
            out += "\t";
            break;
          case "u": {
            const hex = text.slice(pos, pos + 4);
            if (!/^[0-9a-fA-F]{4}$/.test(hex)) {
              throw fail("Invalid \\u escape sequence", pos - 2, Math.min(len, pos + 4));
            }
            out += String.fromCharCode(Number.parseInt(hex, 16));
            pos += 4;
            break;
          }
          default:
            throw fail(`Invalid escape sequence \\${esc}`, pos - 2, pos);
        }
        continue;
      }
      out += text[pos++];
    }
    throw fail("Unterminated string literal", start, len);
  }

  /** @returns {JsonAstNode} */
  function parseNumber() {
    const start = pos;
    if (text[pos] === "-") pos++;
    if (pos >= len) throw fail("Expected digit after '-'", start, pos);
    if (text[pos] === "0") {
      pos++;
    } else if (text[pos] >= "1" && text[pos] <= "9") {
      while (pos < len && text[pos] >= "0" && text[pos] <= "9") pos++;
    } else {
      throw fail("Invalid number", start, Math.min(len, pos + 1));
    }
    let isInt = true;
    if (text[pos] === ".") {
      isInt = false;
      pos++;
      const fracStart = pos;
      while (pos < len && text[pos] >= "0" && text[pos] <= "9") pos++;
      if (pos === fracStart) throw fail("Expected digit after decimal point", start, pos);
    }
    if (text[pos] === "e" || text[pos] === "E") {
      isInt = false;
      pos++;
      if (text[pos] === "+" || text[pos] === "-") pos++;
      const expStart = pos;
      while (pos < len && text[pos] >= "0" && text[pos] <= "9") pos++;
      if (pos === expStart) throw fail("Expected digit in exponent", start, pos);
    }
    const raw = text.slice(start, pos);
    return {
      kind: "number",
      start,
      end: pos,
      raw,
      isInt,
      intVal: isInt ? BigInt(raw) : null,
      numVal: Number(raw),
    };
  }

  /**
   * @param {number} depth
   * @returns {JsonAstNode}
   */
  function parseValue(depth) {
    if (depth > MAX_DEPTH) throw fail(`JSON nesting exceeds ${MAX_DEPTH}`);
    skipWs();
    if (pos >= len) throw fail("Unexpected end of JSON input", Math.max(0, len - 1), len);
    const ch = text[pos];
    if (ch === "{") return parseObject(depth + 1);
    if (ch === "[") return parseArray(depth + 1);
    if (ch === '"') {
      const s = parseString();
      return { kind: "string", start: s.start, end: s.end, value: s.value };
    }
    if (ch === "-" || (ch >= "0" && ch <= "9")) return parseNumber();
    if (text.startsWith("true", pos)) {
      const start = pos;
      pos += 4;
      return { kind: "boolean", start, end: pos, value: true };
    }
    if (text.startsWith("false", pos)) {
      const start = pos;
      pos += 5;
      return { kind: "boolean", start, end: pos, value: false };
    }
    if (text.startsWith("null", pos)) {
      const start = pos;
      pos += 4;
      return { kind: "null", start, end: pos };
    }
    throw fail(`Unexpected character "${ch}"`, pos, pos + 1);
  }

  /**
   * @param {number} depth
   * @returns {JsonAstNode}
   */
  function parseObject(depth) {
    const start = pos;
    pos++;
    /** @type {Map<string, { key: string, keyStart: number, keyEnd: number, value: JsonAstNode }>} */
    const props = new Map();
    /** @type {Array<{ key: string, keyStart: number, keyEnd: number }>} */
    const dupes = [];
    skipWs();
    if (text[pos] === "}") {
      pos++;
      return { kind: "object", start, end: pos, props, dupes };
    }
    while (pos < len) {
      skipWs();
      const k = parseString();
      skipWs();
      if (text[pos] !== ":") throw fail('Expected ":" after object key', pos, pos + 1);
      pos++;
      const value = parseValue(depth);
      if (props.has(k.value)) {
        dupes.push({ key: k.value, keyStart: k.start, keyEnd: k.end });
      }
      props.set(k.value, { key: k.value, keyStart: k.start, keyEnd: k.end, value });
      skipWs();
      if (text[pos] === "}") {
        pos++;
        return { kind: "object", start, end: pos, props, dupes };
      }
      if (text[pos] !== ",") throw fail('Expected "," or "}" in object', pos, pos + 1);
      pos++;
    }
    throw fail("Unterminated object", start, len);
  }

  /**
   * @param {number} depth
   * @returns {JsonAstNode}
   */
  function parseArray(depth) {
    const start = pos;
    pos++;
    /** @type {JsonAstNode[]} */
    const items = [];
    skipWs();
    if (text[pos] === "]") {
      pos++;
      return { kind: "array", start, end: pos, items };
    }
    while (pos < len) {
      items.push(parseValue(depth));
      skipWs();
      if (text[pos] === "]") {
        pos++;
        return { kind: "array", start, end: pos, items };
      }
      if (text[pos] !== ",") throw fail('Expected "," or "]" in array', pos, pos + 1);
      pos++;
    }
    throw fail("Unterminated array", start, len);
  }

  try {
    const value = parseValue(0);
    skipWs();
    if (pos < len) {
      throw fail(`Unexpected trailing character "${text[pos]}"`, pos, pos + 1);
    }
    return { value, error: null };
  } catch (err) {
    const span = /** @type {any} */ (err)?.span ?? { start: Math.min(pos, len), end: len };
    return {
      value: null,
      error: {
        start: span.start,
        end: span.end,
        message: err instanceof Error ? err.message : String(err),
      },
    };
  }
}

/**
 * Check whether a value is a Baseline 2025 JSON.rawJSON object.
 * @param {unknown} v
 * @returns {boolean}
 */
export function isRawJSONValue(v) {
  const ext = /** @type {JSON & { isRawJSON?: (x: unknown) => boolean }} */ (JSON);
  if (typeof ext.isRawJSON === "function") return ext.isRawJSON(v);
  return false;
}

/**
 * Convert a JSON schema numeric bound (including JSON.rawJSON) to its exact string form.
 * @param {unknown} v
 * @returns {string | undefined}
 */
export function rawBoundString(v) {
  if (v === undefined || v === null) return undefined;
  if (typeof v === "bigint" || typeof v === "number" || typeof v === "string") return String(v);
  if (isRawJSONValue(v)) return JSON.stringify(v);
  return undefined;
}
