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
 */
function validateAst(doc, node, rawSchema, path, issues, depth = 0) {
  if (!rawSchema || typeof rawSchema !== "object" || depth > 48) return;
  if (typeof rawSchema.$ref === "string") {
    const target = resolveLocalPointer(doc, rawSchema.$ref);
    if (target) validateAst(doc, node, target, path, issues, depth + 1);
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

  if (Array.isArray(rawSchema.allOf)) {
    for (const branch of rawSchema.allOf) {
      validateAst(doc, node, branch, path, issues, depth + 1);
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
      } else if (hasDefinedProps && rawSchema.additionalProperties === undefined) {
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
 * Lightweight structural well-formedness check for XML / SOAP bodies.
 * @param {string} xmlText
 * @returns {DiagnosticIssue[]}
 */
export function validateXmlPayload(xmlText) {
  const trimmed = xmlText.trim();
  if (!trimmed) {
    return [{ severity: "err", path: "body", msg: "XML payload is empty", start: 0, end: 0 }];
  }
  const tagRe =
    /<!--[\s\S]*?-->|<!\[CDATA\[[\s\S]*?\]\]>|<\?[\s\S]*?\?>|<\/?([A-Za-z_][\w:.-]*)(?:\s[^<>]*?)?(\/?)>/g;
  /** @type {Array<{ name: string, start: number, end: number }>} */
  const stack = [];
  let seenRoot = false;
  let match = tagRe.exec(xmlText);
  while (match !== null) {
    const token = match[0];
    if (token.startsWith("<!--") || token.startsWith("<![CDATA[") || token.startsWith("<?")) {
      match = tagRe.exec(xmlText);
      continue;
    }
    const name = match[1];
    const isClose = token.startsWith("</");
    const isSelf = match[2] === "/";
    if (isClose) {
      const top = stack.pop();
      if (!top || top.name !== name) {
        return [
          {
            severity: "err",
            path: "body",
            msg: `Mismatched closing tag </${name}>`,
            start: match.index,
            end: match.index + token.length,
          },
        ];
      }
    } else if (!isSelf) {
      seenRoot = true;
      stack.push({ name, start: match.index, end: match.index + token.length });
    } else {
      seenRoot = true;
    }
    match = tagRe.exec(xmlText);
  }
  if (!seenRoot) {
    return [
      { severity: "err", path: "body", msg: "No XML element found", start: 0, end: xmlText.length },
    ];
  }
  if (stack.length > 0) {
    const unclosed = stack[stack.length - 1];
    return [
      {
        severity: "err",
        path: "body",
        msg: `Unclosed XML tag <${unclosed.name}>`,
        start: unclosed.start,
        end: unclosed.end,
      },
    ];
  }
  return [];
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

  if (op.security.length > 0) {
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
  if (op.requestRawSchema) {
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
      bodyIssues.push(...validateXmlPayload(body));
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
        validateAst(arena.doc, parsed.value, op.requestRawSchema, "body", bodyIssues);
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
