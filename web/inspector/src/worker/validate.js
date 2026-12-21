// @ts-check

import { resolveLocalPointer } from "./arena.js";
import { isRawJSONValue, parseJsonWithSpans, rawBoundString } from "./json_span.js";

const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;
const DATETIME_RE = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$/;
const INT_STR_RE = /^-?\d+$/;

/**
 * @typedef {{
 *   severity: "err" | "warn",
 *   path: string,
 *   msg: string,
 *   start: number,
 *   end: number,
 * }} DiagnosticIssue
 */

/**
 * @param {import("./json_span.js").JsonAstNode} node
 * @returns {string}
 */
function astValueToKeyString(node) {
  switch (node.kind) {
    case "string":
      return node.value;
    case "number":
      return node.raw;
    case "boolean":
      return String(node.value);
    case "null":
      return "null";
    case "array":
      return `[${node.items.map(astValueToKeyString).join(",")}]`;
    case "object":
      return `{${Array.from(node.props.entries())
        .sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0))
        .map(([k, v]) => `${JSON.stringify(k)}:${astValueToKeyString(v.value)}`)
        .join(",")}}`;
  }
}

/**
 * @param {any} raw
 * @returns {string}
 */
function scalarToCompareString(raw) {
  if (raw === null) return "null";
  if (isRawJSONValue(raw)) return JSON.stringify(raw);
  if (typeof raw === "object") return JSON.stringify(raw);
  return String(raw);
}

/**
 * @param {import("./json_span.js").JsonAstNode} node
 * @param {string} typeName
 */
function matchesType(node, typeName) {
  if (typeName === "integer") return node.kind === "number" && node.isInt;
  if (typeName === "number") return node.kind === "number";
  return node.kind === typeName;
}

/**
 * @param {import("./json_span.js").JsonAstNode} node
 * @param {any} bound
 * @param {boolean} exclusive
 * @param {"min" | "max"} side
 * @returns {boolean}
 */
function checkNumericBound(node, bound, exclusive, side) {
  if (node.kind !== "number") return true;
  const boundStr = rawBoundString(bound);
  if (boundStr === undefined) return true;
  if (node.isInt && node.intVal !== null && INT_STR_RE.test(boundStr)) {
    const b = BigInt(boundStr);
    if (side === "min") return exclusive ? node.intVal > b : node.intVal >= b;
    return exclusive ? node.intVal < b : node.intVal <= b;
  }
  const bNum = Number(boundStr);
  if (Number.isNaN(bNum)) return true;
  if (side === "min") return exclusive ? node.numVal > bNum : node.numVal >= bNum;
  return exclusive ? node.numVal < bNum : node.numVal <= bNum;
}

/**
 * @param {any} doc
 * @param {import("./json_span.js").JsonAstNode} node
 * @param {any} rawSchema
 * @param {string} path
 * @param {DiagnosticIssue[]} issues
 * @param {number} [depth]
 * @param {Set<string>} [knownKeys]
 */
function validateAst(doc, node, rawSchema, path, issues, depth = 0, knownKeys) {
  if (!rawSchema || typeof rawSchema !== "object" || depth > 48) return;
  if (typeof rawSchema.$ref === "string") {
    const target = resolveLocalPointer(doc, rawSchema.$ref);
    if (target) validateAst(doc, node, target, path, issues, depth + 1, knownKeys);
    return;
  }

  if (rawSchema.deprecated) {
    issues.push({
      severity: "warn",
      path,
      msg: "Deprecated schema",
      start: node.start,
      end: node.end,
    });
  }

  let nextKnown = knownKeys;
  if (
    node.kind === "object" &&
    (Array.isArray(rawSchema.allOf) ||
      (rawSchema.properties && (rawSchema.oneOf?.length || rawSchema.anyOf?.length)))
  ) {
    /** @type {Set<string>} */
    const merged = new Set(knownKeys);
    for (const k of Object.keys(inspectXmlSchema(doc, rawSchema).pr)) merged.add(k);
    nextKnown = merged;
  }
  if (Array.isArray(rawSchema.allOf)) {
    for (const branch of rawSchema.allOf) {
      validateAst(doc, node, branch, path, issues, depth + 1, nextKnown);
    }
  }
  if (Array.isArray(rawSchema.anyOf) && rawSchema.anyOf.length > 0) {
    const anyOk = rawSchema.anyOf.some((/** @type {any} */ branch) => {
      /** @type {DiagnosticIssue[]} */
      const tmp = [];
      validateAst(doc, node, branch, path, tmp, depth + 1);
      return !tmp.some((i) => i.severity === "err");
    });
    if (!anyOk) {
      issues.push({
        severity: "err",
        path,
        msg: "Value does not match any branch in anyOf",
        start: node.start,
        end: node.end,
      });
    }
  }
  if (Array.isArray(rawSchema.oneOf) && rawSchema.oneOf.length > 0) {
    let matches = 0;
    for (const branch of rawSchema.oneOf) {
      /** @type {DiagnosticIssue[]} */
      const tmp = [];
      validateAst(doc, node, branch, path, tmp, depth + 1);
      if (!tmp.some((i) => i.severity === "err")) matches++;
    }
    if (matches !== 1) {
      issues.push({
        severity: "err",
        path,
        msg:
          matches === 0
            ? "Value matches no branch in oneOf"
            : `Value matches ${matches} branches in oneOf (expected 1)`,
        start: node.start,
        end: node.end,
      });
    }
  }

  if (node.kind === "null") {
    const types = Array.isArray(rawSchema.type) ? rawSchema.type : [rawSchema.type];
    if (rawSchema.type && !types.includes("null") && !rawSchema.nullable) {
      issues.push({
        severity: "err",
        path,
        msg: `Expected ${types.join(" | ")}, got null`,
        start: node.start,
        end: node.end,
      });
    }
    return;
  }

  if (rawSchema.const !== undefined) {
    const want = scalarToCompareString(rawSchema.const);
    const got = astValueToKeyString(node);
    if (got !== want) {
      issues.push({
        severity: "err",
        path,
        msg: `Expected const ${want}, got ${got}`,
        start: node.start,
        end: node.end,
      });
    }
  }

  if (Array.isArray(rawSchema.enum)) {
    const got = node.kind === "string" ? node.value : astValueToKeyString(node);
    const allowed = rawSchema.enum.map(scalarToCompareString);
    if (!allowed.includes(got)) {
      issues.push({
        severity: "err",
        path,
        msg: `Invalid enum "${got}" (expected: ${allowed.join(" | ")})`,
        start: node.start,
        end: node.end,
      });
    }
  }

  if (rawSchema.type) {
    const types = Array.isArray(rawSchema.type) ? rawSchema.type : [rawSchema.type];
    if (!types.some((/** @type {string} */ t) => matchesType(node, t))) {
      issues.push({
        severity: "err",
        path,
        msg: `Expected ${types.join(" | ")}, got ${node.kind}`,
        start: node.start,
        end: node.end,
      });
      return;
    }
  }

  if (node.kind === "number") {
    if (rawSchema.minimum !== undefined) {
      const excl = rawSchema.exclusiveMinimum === true;
      if (!checkNumericBound(node, rawSchema.minimum, excl, "min")) {
        issues.push({
          severity: "err",
          path,
          msg: `Value ${node.raw} must be ${excl ? ">" : ">="} ${rawBoundString(rawSchema.minimum)}`,
          start: node.start,
          end: node.end,
        });
      }
    }
    if (
      typeof rawSchema.exclusiveMinimum !== "boolean" &&
      rawSchema.exclusiveMinimum !== undefined
    ) {
      if (!checkNumericBound(node, rawSchema.exclusiveMinimum, true, "min")) {
        issues.push({
          severity: "err",
          path,
          msg: `Value ${node.raw} must be > ${rawBoundString(rawSchema.exclusiveMinimum)}`,
          start: node.start,
          end: node.end,
        });
      }
    }
    if (rawSchema.maximum !== undefined) {
      const excl = rawSchema.exclusiveMaximum === true;
      if (!checkNumericBound(node, rawSchema.maximum, excl, "max")) {
        issues.push({
          severity: "err",
          path,
          msg: `Value ${node.raw} must be ${excl ? "<" : "<="} ${rawBoundString(rawSchema.maximum)}`,
          start: node.start,
          end: node.end,
        });
      }
    }
    if (
      typeof rawSchema.exclusiveMaximum !== "boolean" &&
      rawSchema.exclusiveMaximum !== undefined
    ) {
      if (!checkNumericBound(node, rawSchema.exclusiveMaximum, true, "max")) {
        issues.push({
          severity: "err",
          path,
          msg: `Value ${node.raw} must be < ${rawBoundString(rawSchema.exclusiveMaximum)}`,
          start: node.start,
          end: node.end,
        });
      }
    }
  }

  if (node.kind === "string") {
    if (typeof rawSchema.minLength === "number" && node.value.length < rawSchema.minLength) {
      issues.push({
        severity: "err",
        path,
        msg: `String length ${node.value.length} < minLength ${rawSchema.minLength}`,
        start: node.start,
        end: node.end,
      });
    }
    if (typeof rawSchema.maxLength === "number" && node.value.length > rawSchema.maxLength) {
      issues.push({
        severity: "err",
        path,
        msg: `String length ${node.value.length} > maxLength ${rawSchema.maxLength}`,
        start: node.start,
        end: node.end,
      });
    }
    if (typeof rawSchema.pattern === "string") {
      try {
        if (!new RegExp(rawSchema.pattern).test(node.value)) {
          issues.push({
            severity: "err",
            path,
            msg: `Value does not match pattern /${rawSchema.pattern}/`,
            start: node.start,
            end: node.end,
          });
        }
      } catch {
        // Ignore invalid regex in source schema.
      }
    }
    if (rawSchema.format === "uuid" && !UUID_RE.test(node.value)) {
      issues.push({
        severity: "err",
        path,
        msg: "Expected UUID format",
        start: node.start,
        end: node.end,
      });
    } else if (rawSchema.format === "email" && !EMAIL_RE.test(node.value)) {
      issues.push({
        severity: "err",
        path,
        msg: "Expected email format",
        start: node.start,
        end: node.end,
      });
    } else if (rawSchema.format === "date" && !DATE_RE.test(node.value)) {
      issues.push({
        severity: "err",
        path,
        msg: "Expected YYYY-MM-DD date",
        start: node.start,
        end: node.end,
      });
    } else if (rawSchema.format === "date-time" && !DATETIME_RE.test(node.value)) {
      issues.push({
        severity: "err",
        path,
        msg: "Expected RFC 3339 date-time",
        start: node.start,
        end: node.end,
      });
    } else if (rawSchema.format === "uri") {
      try {
        new URL(node.value);
      } catch {
        issues.push({
          severity: "err",
          path,
          msg: "Expected valid URI",
          start: node.start,
          end: node.end,
        });
      }
    }
  }

  if (node.kind === "array") {
    if (typeof rawSchema.minItems === "number" && node.items.length < rawSchema.minItems) {
      issues.push({
        severity: "err",
        path,
        msg: `Array length ${node.items.length} < minItems ${rawSchema.minItems}`,
        start: node.start,
        end: node.end,
      });
    }
    if (typeof rawSchema.maxItems === "number" && node.items.length > rawSchema.maxItems) {
      issues.push({
        severity: "err",
        path,
        msg: `Array length ${node.items.length} > maxItems ${rawSchema.maxItems}`,
        start: node.start,
        end: node.end,
      });
    }
    if (rawSchema.uniqueItems) {
      const seen = new Set();
      node.items.forEach((item, i) => {
        const key = astValueToKeyString(item);
        if (seen.has(key)) {
          issues.push({
            severity: "err",
            path: `${path}[${i}]`,
            msg: "Duplicate array item",
            start: item.start,
            end: item.end,
          });
        }
        seen.add(key);
      });
    }
    if (rawSchema.items) {
      node.items.forEach((item, i) => {
        validateAst(doc, item, rawSchema.items, `${path}[${i}]`, issues, depth + 1);
      });
    }
  }

  if (node.kind === "object") {
    for (const dupe of node.dupes) {
      issues.push({
        severity: "err",
        path: `${path}.${dupe.key}`,
        msg: `Duplicate key "${dupe.key}"`,
        start: dupe.keyStart,
        end: dupe.keyEnd,
      });
    }
    const props = rawSchema.properties || {};
    const reqList = Array.isArray(rawSchema.required) ? rawSchema.required : [];
    for (const reqKey of reqList) {
      if (!node.props.has(reqKey)) {
        issues.push({
          severity: "err",
          path: `${path}.${reqKey}`,
          msg: `Missing required field "${reqKey}"`,
          start: node.start,
          end: Math.min(node.end, node.start + 1),
        });
      }
    }
    const hasDefinedProps = Object.keys(props).length > 0;
    for (const [k, entry] of node.props.entries()) {
      if (k in props) {
        const subBefore = issues.length;
        validateAst(doc, entry.value, props[k], `${path}.${k}`, issues, depth + 1);
        for (let i = subBefore; i < issues.length; i++) {
          if (
            issues[i].start === entry.value.start &&
            issues[i].msg.startsWith("Missing required")
          ) {
            issues[i].start = entry.keyStart;
            issues[i].end = entry.keyEnd;
          }
        }
      } else if (rawSchema.additionalProperties === false) {
        issues.push({
          severity: "err",
          path: `${path}.${k}`,
          msg: `Disallowed property "${k}"`,
          start: entry.keyStart,
          end: entry.keyEnd,
        });
      } else if (
        hasDefinedProps &&
        rawSchema.additionalProperties === undefined &&
        !nextKnown?.has(k)
      ) {
        issues.push({
          severity: "warn",
          path: `${path}.${k}`,
          msg: `Unknown field "${k}"`,
          start: entry.keyStart,
          end: entry.keyEnd,
        });
      }
    }
  }
}

/**
 * @typedef {{
 *   t: string,
 *   a: Map<string, { v: string, s: number, e: number }>,
 *   c: XmlEl[],
 *   x: string,
 *   s: number,
 *   oe: number,
 *   e: number,
 *   te: number,
 * }} XmlEl
 */

/** @type {Record<string, string>} */
const XML_ENT = { lt: "<", gt: ">", quot: '"', apos: "'", amp: "&" };

/** @param {string} s */
function decodeXml(s) {
  return s.replace(/&(lt|gt|quot|apos|amp);/g, (m, k) => XML_ENT[/** @type {string} */ (k)] || m);
}

/** @param {string} name */
function xmlLocal(name) {
  const i = name.indexOf(":");
  return i === -1 ? name : name.slice(i + 1);
}

/**
 * Parse XML into a span-tracked element tree with well-formedness diagnostics.
 * @param {string} xmlText
 * @returns {{ root: XmlEl | null, error: DiagnosticIssue | null }}
 */
function parseXmlWithSpans(xmlText) {
  /** @param {string} msg @param {number} start @param {number} end */
  const fail = (msg, start, end) => ({
    root: null,
    error: /** @type {DiagnosticIssue} */ ({ severity: "err", path: "body", msg, start, end }),
  });

  if (!xmlText.trim()) return fail("XML payload is empty", 0, 0);

  const tagRe =
    /<!--[\s\S]*?-->|<!\[CDATA\[([\s\S]*?)\]\]>|<\?[\s\S]*?\?>|<!DOCTYPE[\s\S]*?>|<\/?([A-Za-z_][\w:.-]*)((?:\s+[^<>]*?)?)(\/?)>/g;
  const attrRe = /([A-Za-z_][\w:.-]*)\s*=\s*(?:"([^"]*)"|'([^']*)')/g;
  /** @type {XmlEl[]} */
  const stack = [];
  /** @type {XmlEl | null} */
  let root = null;
  let prev = 0;

  for (let m = tagRe.exec(xmlText); m !== null; m = tagRe.exec(xmlText)) {
    const gap = xmlText.slice(prev, m.index);
    const lt = gap.indexOf("<");
    if (lt !== -1) return fail("Malformed XML tag (missing '>')", prev + lt, m.index);
    if (stack.length) {
      if (gap) stack[stack.length - 1].x += decodeXml(gap);
    } else if (gap.trim()) {
      return fail("Unexpected text outside root XML element", prev, m.index);
    }

    const tok = m[0];
    prev = m.index + tok.length;

    if (tok.startsWith("<![CDATA[")) {
      if (stack.length) stack[stack.length - 1].x += m[1] || "";
      continue;
    }
    if (tok[1] === "!" || tok[1] === "?") continue;

    const name = m[2];
    if (tok[1] === "/") {
      const top = stack.pop();
      if (!top || top.t !== name) return fail(`Mismatched closing tag </${name}>`, m.index, prev);
      top.te = m.index;
      top.e = prev;
      continue;
    }

    /** @type {Map<string, { v: string, s: number, e: number }>} */
    const a = new Map();
    if (m[3]) {
      const base = m.index + 1 + name.length;
      attrRe.lastIndex = 0;
      for (let am = attrRe.exec(m[3]); am !== null; am = attrRe.exec(m[3])) {
        a.set(am[1], {
          v: decodeXml(am[2] ?? am[3] ?? ""),
          s: base + am.index,
          e: base + am.index + am[0].length,
        });
      }
    }

    const isSelf = m[4] === "/";
    /** @type {XmlEl} */
    const el = { t: name, a, c: [], x: "", s: m.index, oe: prev, e: prev, te: prev };
    if (stack.length) stack[stack.length - 1].c.push(el);
    else if (root) return fail(`Multiple root XML elements (<${name}>)`, m.index, prev);
    else root = el;
    if (!isSelf) stack.push(el);
  }

  const tail = xmlText.slice(prev);
  const tlt = tail.indexOf("<");
  if (tlt !== -1) return fail("Malformed XML tag (missing '>')", prev + tlt, xmlText.length);
  if (!root) return fail("No XML element found", 0, xmlText.length);
  if (stack.length) {
    const u = stack[stack.length - 1];
    return fail(`Unclosed XML tag <${u.t}>`, u.s, u.oe);
  }
  if (tail.trim()) return fail("Unexpected text outside root XML element", prev, xmlText.length);
  return { root, error: null };
}

/**
 * @typedef {{
 *   ty: Set<string>,
 *   nil: boolean,
 *   pr: Record<string, any>,
 *   it: any,
 *   wr: boolean,
 *   xn: string,
 * }} XmlSchemaInfo
 */

/**
 * Inspect resolved schema hints for XML->AST projection.
 * @param {any} doc
 * @param {any} rawSchema
 * @param {number} [depth]
 * @returns {XmlSchemaInfo}
 */
function inspectXmlSchema(doc, rawSchema, depth = 0) {
  /** @type {XmlSchemaInfo} */
  const info = { ty: new Set(), nil: false, pr: {}, it: null, wr: false, xn: "" };
  if (!rawSchema || typeof rawSchema !== "object" || depth > 12) return info;
  if (typeof rawSchema.$ref === "string") {
    const t = resolveLocalPointer(doc, rawSchema.$ref);
    const sub = t ? inspectXmlSchema(doc, t, depth + 1) : info;
    if (rawSchema.xml?.name) sub.xn = rawSchema.xml.name;
    return sub;
  }
  if (rawSchema.xml?.name) info.xn = rawSchema.xml.name;
  if (rawSchema.xml?.wrapped) info.wr = true;
  if (rawSchema.nullable) info.nil = true;
  const ts = Array.isArray(rawSchema.type)
    ? rawSchema.type
    : rawSchema.type
      ? [rawSchema.type]
      : [];
  for (const t of ts) {
    info.ty.add(String(t));
    if (t === "null") info.nil = true;
  }
  if (rawSchema.properties && typeof rawSchema.properties === "object") {
    info.ty.add("object");
    Object.assign(info.pr, rawSchema.properties);
  }
  if (rawSchema.items) {
    info.ty.add("array");
    info.it = rawSchema.items;
  }
  for (const k of ["allOf", "oneOf", "anyOf"]) {
    if (!Array.isArray(rawSchema[k])) continue;
    for (const br of rawSchema[k]) {
      const sub = inspectXmlSchema(doc, br, depth + 1);
      for (const t of sub.ty) info.ty.add(t);
      if (sub.nil) info.nil = true;
      Object.assign(info.pr, sub.pr);
      if (!info.it && sub.it) info.it = sub.it;
      if (sub.wr) info.wr = true;
    }
  }
  return info;
}

/**
 * Convert XML text/attribute content to a typed JsonAstNode using schema hints.
 * @param {string} raw
 * @param {number} s0
 * @param {number} s1
 * @param {XmlSchemaInfo | null} si
 * @returns {import("./json_span.js").JsonAstNode}
 */
function xmlScalar(raw, s0, s1, si) {
  if (!si || si.ty.has("string")) return { kind: "string", value: raw, start: s0, end: s1 };
  const tr = raw.trim();
  if (
    (si.ty.has("integer") || si.ty.has("number")) &&
    /^-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?$/.test(tr)
  ) {
    const isInt = INT_STR_RE.test(tr);
    return {
      kind: "number",
      raw: tr,
      numVal: Number(tr),
      isInt,
      intVal: isInt ? BigInt(tr) : null,
      start: s0,
      end: s1,
    };
  }
  if (si.ty.has("boolean") && (tr === "true" || tr === "false")) {
    return { kind: "boolean", value: tr === "true", start: s0, end: s1 };
  }
  return { kind: "string", value: raw, start: s0, end: s1 };
}

/**
 * Project a parsed XML element onto a JsonAstNode so validateAst() enforces the full schema contract.
 * @param {any} doc
 * @param {XmlEl} el
 * @param {any} rawSchema
 * @param {number} [depth]
 * @returns {import("./json_span.js").JsonAstNode}
 */
function xmlNodeToAst(doc, el, rawSchema, depth = 0) {
  const info = inspectXmlSchema(doc, rawSchema);
  if ((el.a.get("xsi:nil") || el.a.get("nil"))?.v === "true") {
    return { kind: "null", start: el.s, end: el.oe };
  }
  if (
    depth > 0 &&
    info.nil &&
    !el.c.length &&
    !el.x.trim() &&
    !el.a.size &&
    !info.ty.has("string")
  ) {
    return { kind: "null", start: el.s, end: el.oe };
  }
  if (info.ty.has("array") && info.wr && !info.ty.has("object")) {
    return {
      kind: "array",
      items: el.c.map((c) => xmlNodeToAst(doc, c, info.it, depth + 1)),
      start: el.s,
      end: el.e,
    };
  }

  const isObj =
    el.c.length > 0 || (info.ty.has("object") && (!el.x.trim() || !info.ty.has("string")));
  if (isObj && depth < 32) {
    /** @type {Map<string, string>} */
    const tagMap = new Map();
    let textKey = "";
    for (const [k, ps] of Object.entries(info.pr)) {
      tagMap.set(k, k);
      const xm =
        ps?.xml || (typeof ps?.$ref === "string" ? resolveLocalPointer(doc, ps.$ref)?.xml : null);
      if (typeof xm?.name === "string" && xm.name) tagMap.set(xm.name, k);
      if (xm?.nodeType === "text") textKey = k;
    }

    /** @type {Map<string, { key: string, keyStart: number, keyEnd: number, value: import("./json_span.js").JsonAstNode }>} */
    const props = new Map();
    /** @type {Array<{ key: string, keyStart: number, keyEnd: number }>} */
    const dupes = [];

    for (const [ak, av] of el.a.entries()) {
      if (ak === "xmlns" || ak.startsWith("xmlns:") || ak.startsWith("xsi:")) continue;
      const pk = tagMap.get(ak) || tagMap.get(xmlLocal(ak)) || ak;
      const ps = info.pr[pk];
      const pi = ps ? inspectXmlSchema(doc, ps) : null;
      props.set(pk, {
        key: pk,
        keyStart: av.s,
        keyEnd: av.e,
        value: xmlScalar(av.v, av.s, av.e, pi),
      });
    }

    if (textKey && !props.has(textKey) && el.x.trim()) {
      const ps = info.pr[textKey];
      const pi = ps ? inspectXmlSchema(doc, ps) : null;
      const s0 = el.oe === el.e ? el.s : el.oe;
      const s1 = Math.max(s0, el.te);
      props.set(textKey, {
        key: textKey,
        keyStart: s0,
        keyEnd: s1,
        value: xmlScalar(el.x, s0, s1, pi),
      });
    }

    /** @type {Map<string, XmlEl[]>} */
    const grouped = new Map();
    for (const ch of el.c) {
      const loc = xmlLocal(ch.t);
      const pk = tagMap.get(ch.t) || tagMap.get(loc) || loc;
      const arr = grouped.get(pk) || [];
      arr.push(ch);
      grouped.set(pk, arr);
    }

    for (const [pk, nodes] of grouped.entries()) {
      const ps = info.pr[pk];
      const pi = ps ? inspectXmlSchema(doc, ps) : null;
      if (pi?.ty.has("array") && !pi.wr) {
        props.set(pk, {
          key: pk,
          keyStart: nodes[0].s,
          keyEnd: nodes[0].oe,
          value: {
            kind: "array",
            items: nodes.map((n) => xmlNodeToAst(doc, n, pi.it, depth + 1)),
            start: nodes[0].s,
            end: nodes[nodes.length - 1].e,
          },
        });
      } else {
        for (let i = 1; i < nodes.length; i++) {
          dupes.push({ key: pk, keyStart: nodes[i].s, keyEnd: nodes[i].oe });
        }
        const n = nodes[nodes.length - 1];
        props.set(pk, {
          key: pk,
          keyStart: n.s,
          keyEnd: n.oe,
          value: xmlNodeToAst(doc, n, ps, depth + 1),
        });
      }
    }
    return { kind: "object", props, dupes, start: el.s, end: el.oe };
  }

  const s0 = el.oe === el.e ? el.s : el.oe;
  return xmlScalar(el.x, s0, Math.max(s0, el.te), info);
}

/**
 * Validate XML / SOAP well-formedness and, when a schema is provided, enforce schema contract rules.
 * @param {string} xmlText
 * @param {any} [doc]
 * @param {any} [rawSchema]
 * @returns {DiagnosticIssue[]}
 */
export function validateXmlPayload(xmlText, doc, rawSchema) {
  const parsed = parseXmlWithSpans(xmlText);
  if (parsed.error) return [parsed.error];
  if (!parsed.root || !doc || !rawSchema) return [];

  const rootInfo = inspectXmlSchema(doc, rawSchema);
  let target = parsed.root;
  if (xmlLocal(target.t) === "Envelope" && rootInfo.xn && rootInfo.xn !== "Envelope") {
    const bodyEl = target.c.find((c) => xmlLocal(c.t) === "Body");
    if (bodyEl?.c[0]) target = bodyEl.c[0];
  }

  /** @type {DiagnosticIssue[]} */
  const issues = [];
  if (rootInfo.xn && target.t !== rootInfo.xn && xmlLocal(target.t) !== rootInfo.xn) {
    issues.push({
      severity: "err",
      path: "body",
      msg: `Expected root element <${rootInfo.xn}>, got <${target.t}>`,
      start: target.s,
      end: target.oe,
    });
  }
  validateAst(doc, xmlNodeToAst(doc, target, rawSchema, 0), rawSchema, "body", issues);
  return issues;
}

/**
 * Validate a single parameter input field.
 * @param {any} param
 * @param {string} rawValue
 * @returns {string}
 */
export function validateParamValue(param, rawValue) {
  const val = String(rawValue ?? "");
  if (!val.trim()) {
    return param.required ? `Required ${param.in} parameter "${param.name}"` : "";
  }
  const s = param.schema || {};
  if (s.type === "integer") {
    if (!INT_STR_RE.test(val.trim())) return `Expected integer for "${param.name}"`;
    const big = BigInt(val.trim());
    const min = rawBoundString(s.minimum);
    const max = rawBoundString(s.maximum);
    if (min !== undefined && INT_STR_RE.test(min) && big < BigInt(min)) {
      return `Must be >= ${min}`;
    }
    if (max !== undefined && INT_STR_RE.test(max) && big > BigInt(max)) {
      return `Must be <= ${max}`;
    }
  } else if (s.type === "number" && Number.isNaN(Number(val.trim()))) {
    return `Expected number for "${param.name}"`;
  } else if (s.type === "boolean" && val.trim() !== "true" && val.trim() !== "false") {
    return `Expected "true" or "false" for "${param.name}"`;
  }
  if (Array.isArray(s.enum) && !s.enum.map(scalarToCompareString).includes(val)) {
    return `Must be one of: ${s.enum.map(scalarToCompareString).join(" | ")}`;
  }
  if (typeof s.pattern === "string") {
    try {
      if (!new RegExp(s.pattern).test(val)) return `Must match /${s.pattern}/`;
    } catch {
      // Ignore bad schema regex.
    }
  }
  if (s.format === "uuid" && !UUID_RE.test(val.trim())) return "Expected UUID";
  return "";
}

/**
 * Validate an operation request (auth, parameters, and JSON/XML body).
 * @param {any} arena
 * @param {any} op
 * @param {{
 *   contentType?: string,
 *   bodyText?: string,
 *   params?: Record<string, string>,
 *   authValue?: string,
 * }} draft
 */
export function validateOperationRequest(arena, op, draft) {
  /** @type {DiagnosticIssue[]} */
  const bodyIssues = [];
  /** @type {Record<string, string>} */
  const paramIssues = {};
  let authIssue = "";

  const authRequired =
    op.security.length > 0 &&
    !op.security.some((/** @type {Record<string, any>} */ r) => Object.keys(r || {}).length === 0);
  if (authRequired) {
    const val = String(draft.authValue ?? "").trim();
    if (!val) {
      authIssue = "Required credential missing";
    }
  }

  for (const p of op.parameters) {
    const msg = validateParamValue(p, draft.params?.[p.name] ?? "");
    if (msg) paramIssues[p.name] = msg;
  }

  const ct = draft.contentType || op.requestContentType || "";
  const body = String(draft.bodyText ?? "");
  const matchedMedia = Array.isArray(op.requestMedia)
    ? op.requestMedia.find((/** @type {any} */ m) => m.contentType === ct)
    : null;
  const activeSchema = matchedMedia ? matchedMedia.rawSchema : op.requestRawSchema;
  if (activeSchema) {
    if (!body.trim()) {
      if (op.requestRequired) {
        bodyIssues.push({
          severity: "err",
          path: "body",
          msg: "Request body is required",
          start: 0,
          end: 0,
        });
      }
    } else if (/\bxml\b/i.test(ct)) {
      bodyIssues.push(...validateXmlPayload(body, arena.doc, activeSchema));
    } else {
      const parsed = parseJsonWithSpans(body);
      if (parsed.error) {
        bodyIssues.push({
          severity: "err",
          path: "body",
          msg: parsed.error.message,
          start: parsed.error.start,
          end: parsed.error.end,
        });
      } else if (parsed.value) {
        validateAst(arena.doc, parsed.value, activeSchema, "body", bodyIssues);
      }
    }
  }

  const errorCount =
    bodyIssues.filter((i) => i.severity === "err").length +
    Object.keys(paramIssues).length +
    (authIssue ? 1 : 0);
  const warnCount = bodyIssues.filter((i) => i.severity === "warn").length;

  return {
    ok: errorCount === 0,
    errorCount,
    warnCount,
    authIssue,
    paramIssues,
    bodyIssues,
  };
}
