// @ts-check

import { parseJSONPreservingBigInts } from "../../../src/apic.js";
import { isRawJSONValue, rawBoundString } from "./json_span.js";

const HTTP_METHODS = ["get", "put", "post", "delete", "options", "head", "patch", "trace", "query"];
const MAX_SUMMARY_FIELDS = 128;

/**
 * @param {string} a
 * @param {string} b
 */
function cmpStr(a, b) {
  return a < b ? -1 : a > b ? 1 : 0;
}

/**
 * @param {string} a
 * @param {string} b
 */
function cmpStatus(a, b) {
  if (a === "default") return 1;
  if (b === "default") return -1;
  const na = Number(a);
  const nb = Number(b);
  if (!Number.isNaN(na) && !Number.isNaN(nb) && na !== nb) return na - nb;
  return cmpStr(a, b);
}

/** @param {string} seg */
function escapePtr(seg) {
  return String(seg).replace(/~/g, "~0").replace(/\//g, "~1");
}

/** @param {string} base @param {...string} segs */
function joinPtr(base, ...segs) {
  let out = base || "#";
  for (const s of segs) {
    out += `/${escapePtr(s)}`;
  }
  return out;
}

/**
 * Resolve a local JSON pointer inside an OpenAPI 3.2.1 document.
 * @param {any} doc
 * @param {string} ref
 * @returns {any | null}
 */
export function resolveLocalPointer(doc, ref) {
  if (!ref?.startsWith("#/")) return null;
  const parts = ref
    .slice(2)
    .split("/")
    .map((p) => p.replace(/~1/g, "/").replace(/~0/g, "~"));
  let cur = doc;
  for (const part of parts) {
    if (!cur || typeof cur !== "object" || !(part in cur)) return null;
    cur = cur[part];
  }
  return cur;
}

/** @param {string} ptr */
function componentSchemaName(ptr) {
  const prefix = "#/components/schemas/";
  if (!ptr.startsWith(prefix)) return "";
  const rest = ptr.slice(prefix.length);
  if (rest.includes("/")) return "";
  return rest.replace(/~1/g, "/").replace(/~0/g, "~");
}

/**
 * Dereference local $ref chain with cycle guard while preserving final pointer.
 * @param {any} doc
 * @param {any} schema
 * @param {string} [pointer]
 * @returns {{ schema: any, refName: string, pointer: string, schemaName: string }}
 */
export function derefSchema(doc, schema, pointer = "") {
  let cur = schema;
  let refName = "";
  let curPtr = pointer;
  let schemaName = componentSchemaName(curPtr);
  const seen = new Set();
  while (cur && typeof cur === "object" && typeof cur.$ref === "string") {
    if (seen.has(cur.$ref)) break;
    seen.add(cur.$ref);
    curPtr = cur.$ref;
    const comp = componentSchemaName(curPtr);
    if (comp) schemaName = comp;
    const tail = cur.$ref.split("/").pop() || "";
    if (tail) refName = tail.replace(/~1/g, "/").replace(/~0/g, "~");
    const next = resolveLocalPointer(doc, cur.$ref);
    if (!next) break;
    cur = next;
  }
  return { schema: cur, refName, pointer: curPtr, schemaName };
}

/**
 * Detect nullable wrappers (type: [T, "null"], nullable: true, or anyOf/oneOf with null branch).
 * @param {any} doc
 * @param {any} rawSchema
 * @param {string} pointer
 */
function unwrapNullable(doc, rawSchema, pointer) {
  const d = derefSchema(doc, rawSchema, pointer);
  const s = d.schema;
  if (!s || typeof s !== "object") {
    return { ...d, nullable: false };
  }
  let nullable = Boolean(s.nullable);
  if (Array.isArray(s.type) && s.type.includes("null")) {
    nullable = true;
  }
  for (const key of ["anyOf", "oneOf"]) {
    const branches = s[key];
    if (!Array.isArray(branches) || branches.length < 2) continue;
    /** @type {Array<{ idx: number, branch: any }>} */
    const nonNull = [];
    let hasNull = false;
    branches.forEach((b, idx) => {
      const bd = derefSchema(doc, b, d.pointer ? joinPtr(d.pointer, key, String(idx)) : "");
      if (bd.schema?.type === "null") hasNull = true;
      else nonNull.push({ idx, branch: b });
    });
    if (hasNull && nonNull.length === 1) {
      const only = nonNull[0];
      const innerPtr = d.pointer ? joinPtr(d.pointer, key, String(only.idx)) : "";
      const inner = derefSchema(doc, only.branch, innerPtr);
      return { ...inner, nullable: true };
    }
  }
  return { ...d, nullable };
}

/**
 * Keys exclusively required by competing oneOf branches (not required by parent or chosen branch).
 * @param {any} doc
 * @param {any} parent
 * @param {any[]} branches
 * @param {number} chosenIdx
 * @returns {Set<string>}
 */
function oneOfExcludedKeys(doc, parent, branches, chosenIdx) {
  const rawChosen = branches[chosenIdx] ?? branches[0];
  const chosen =
    rawChosen && typeof rawChosen.$ref === "string"
      ? resolveLocalPointer(doc, rawChosen.$ref) || rawChosen
      : rawChosen;
  /** @type {Set<string>} */
  const keep = new Set([
    ...(Array.isArray(parent.required) ? parent.required : []),
    ...(Array.isArray(chosen?.required) ? chosen.required : []),
  ]);
  /** @type {Set<string>} */
  const excluded = new Set();
  branches.forEach((/** @type {any} */ br, /** @type {number} */ idx) => {
    if (idx === chosenIdx || !br || typeof br !== "object") return;
    const t = typeof br.$ref === "string" ? resolveLocalPointer(doc, br.$ref) || br : br;
    if (Array.isArray(t?.required)) {
      for (const k of t.required) {
        if (!keep.has(k)) excluded.add(String(k));
      }
    }
  });
  return excluded;
}

/**
 * Synthesize a sample for oneOf/anyOf, merging parent object properties when branches
 * only add constraints (e.g. mutually exclusive `required` keys).
 * @param {any} doc
 * @param {any} parentSchema
 * @param {any[]} branches
 * @param {boolean} isOneOf
 * @param {number} depth
 * @param {Set<string>} seen
 * @returns {any}
 */
function buildUnionSampleNode(doc, parentSchema, branches, isOneOf, depth, seen) {
  const chosenIdx = Math.max(
    0,
    branches.findIndex((/** @type {any} */ b) => b?.type !== "null"),
  );
  const rawChosen = branches[chosenIdx] ?? branches[0];
  const parentHasObj =
    parentSchema.type === "object" ||
    (Array.isArray(parentSchema.type) && parentSchema.type.includes("object")) ||
    Boolean(parentSchema.properties && typeof parentSchema.properties === "object");

  if (!parentHasObj) return buildSampleNode(doc, rawChosen, depth + 1, seen);

  let chosen = rawChosen;
  let nextSeen = seen;
  if (rawChosen && typeof rawChosen === "object" && typeof rawChosen.$ref === "string") {
    if (seen.has(rawChosen.$ref)) {
      return `<circular:${rawChosen.$ref.split("/").pop() || rawChosen.$ref}>`;
    }
    const target = resolveLocalPointer(doc, rawChosen.$ref);
    if (target && typeof target === "object") {
      chosen = target;
      nextSeen = new Set(seen);
      nextSeen.add(rawChosen.$ref);
    }
  }

  if (
    !chosen ||
    typeof chosen !== "object" ||
    (chosen.type && chosen.type !== "object" && !Array.isArray(chosen.type))
  ) {
    return buildSampleNode(doc, rawChosen, depth + 1, seen);
  }

  /** @type {Record<string, any>} */
  const mergedProps = { ...(parentSchema.properties || {}), ...(chosen.properties || {}) };
  const excluded = isOneOf ? oneOfExcludedKeys(doc, parentSchema, branches, chosenIdx) : new Set();

  /** @type {Record<string, any>} */
  const obj = {};
  for (const k of Object.keys(mergedProps).slice(0, 32)) {
    if (!excluded.has(k)) obj[k] = buildSampleNode(doc, mergedProps[k], depth + 1, nextSeen);
  }
  if (Array.isArray(chosen.allOf) && chosen.allOf.length > 0) {
    const extra = buildSampleNode(doc, chosen, depth + 1, nextSeen);
    if (extra && typeof extra === "object" && !Array.isArray(extra) && !isRawJSONValue(extra)) {
      Object.assign(obj, extra);
    }
  }
  return obj;
}

/**
 * @param {any} doc
 * @param {any} rawSchema
 * @param {number} [depth]
 * @param {Set<string>} [seen]
 * @returns {any}
 */
function buildSampleNode(doc, rawSchema, depth = 0, seen = new Set()) {
  if (!rawSchema || typeof rawSchema !== "object" || depth > 8) return null;
  if (typeof rawSchema.$ref === "string") {
    const name = rawSchema.$ref.split("/").pop() || rawSchema.$ref;
    if (seen.has(rawSchema.$ref)) return `<circular:${name}>`;
    const target = resolveLocalPointer(doc, rawSchema.$ref);
    if (!target) return null;
    const next = new Set(seen);
    next.add(rawSchema.$ref);
    return buildSampleNode(doc, target, depth + 1, next);
  }
  if (rawSchema.example !== undefined) return rawSchema.example;
  if (Array.isArray(rawSchema.examples) && rawSchema.examples.length > 0) {
    return rawSchema.examples[0];
  }
  if (rawSchema.const !== undefined) return rawSchema.const;
  if (rawSchema.default !== undefined) return rawSchema.default;
  if (Array.isArray(rawSchema.enum) && rawSchema.enum.length > 0) return rawSchema.enum[0];
  if (Array.isArray(rawSchema.oneOf) && rawSchema.oneOf.length > 0) {
    return buildUnionSampleNode(doc, rawSchema, rawSchema.oneOf, true, depth, seen);
  }
  if (Array.isArray(rawSchema.anyOf) && rawSchema.anyOf.length > 0) {
    return buildUnionSampleNode(doc, rawSchema, rawSchema.anyOf, false, depth, seen);
  }
  if (Array.isArray(rawSchema.allOf) && rawSchema.allOf.length > 0) {
    /** @type {Record<string, any>} */
    const merged = {};
    /** @type {Record<string, any>} */
    const scalar = {};
    let hasObj = Boolean(rawSchema.properties);
    for (const branch of rawSchema.allOf) {
      let b = branch;
      let bs = seen;
      while (b && typeof b.$ref === "string") {
        if (bs.has(b.$ref)) {
          b = null;
          break;
        }
        const next = new Set(bs);
        next.add(b.$ref);
        bs = next;
        b = resolveLocalPointer(doc, b.$ref);
      }
      if (!b || typeof b !== "object") continue;
      if (
        b.properties ||
        b.type === "object" ||
        Array.isArray(b.allOf) ||
        Array.isArray(b.oneOf) ||
        Array.isArray(b.anyOf)
      ) {
        const val = buildSampleNode(doc, branch, depth + 1, seen);
        if (val && typeof val === "object" && !Array.isArray(val) && !isRawJSONValue(val)) {
          if (Object.keys(val).length || !Object.keys(scalar).length) {
            Object.assign(merged, val);
            hasObj = hasObj || Object.keys(val).length > 0;
          }
        } else if (val !== null && val !== undefined) {
          return val;
        }
      } else {
        Object.assign(scalar, b);
      }
    }
    if (hasObj) {
      if (rawSchema.properties && typeof rawSchema.properties === "object") {
        for (const k of Object.keys(rawSchema.properties).slice(0, 32)) {
          merged[k] = buildSampleNode(doc, rawSchema.properties[k], depth + 1, seen);
        }
      }
      return merged;
    }
    return Object.keys(scalar).length ? buildSampleNode(doc, scalar, depth + 1, seen) : merged;
  }

  const rawType = Array.isArray(rawSchema.type)
    ? rawSchema.type.find((/** @type {string} */ t) => t !== "null") || "null"
    : rawSchema.type || (rawSchema.properties ? "object" : rawSchema.items ? "array" : "string");

  switch (rawType) {
    case "object": {
      /** @type {Record<string, any>} */
      const obj = {};
      const props = rawSchema.properties || {};
      const req = new Set(Array.isArray(rawSchema.required) ? rawSchema.required : []);
      const keys = Object.keys(props).sort((a, b) => Number(req.has(b)) - Number(req.has(a)));
      for (const k of keys.slice(0, 32)) {
        obj[k] = buildSampleNode(doc, props[k], depth + 1, seen);
      }
      return obj;
    }
    case "array":
      return [buildSampleNode(doc, rawSchema.items, depth + 1, seen)];
    case "integer":
      return rawSchema.minimum !== undefined ? rawSchema.minimum : 0;
    case "number":
      return rawSchema.minimum !== undefined ? rawSchema.minimum : 0;
    case "boolean":
      return false;
    case "null":
      return null;
    default: {
      switch (rawSchema.format) {
        case "uuid":
          return "0195f4c0-7e00-7000-8000-1a2b3c4d5e6f";
        case "date-time":
          return "2026-12-20T00:00:00Z";
        case "date":
          return "2026-12-20";
        case "email":
          return "dev@example.test";
        case "uri":
          return "https://example.test";
        default: {
          const m =
            typeof rawSchema.pattern === "string" &&
            /^\^?(?:\[0-9\]|\\d)(?:\{(\d+)(?:,\d*)?\}|[+*])\$?$/.exec(rawSchema.pattern);
          let s = m ? "0".repeat(Math.min(32, m[1] ? Number(m[1]) : 1)) : "string";
          const min = Number(rawSchema.minLength);
          if (Number.isInteger(min) && min > s.length) {
            const target = Math.min(32, min);
            const unit = s || "0";
            s = unit.repeat(Math.ceil(target / unit.length)).slice(0, target);
          }
          const max = Number(rawSchema.maxLength);
          if (Number.isInteger(max) && max >= 0 && s.length > max) s = s.slice(0, max);
          return s;
        }
      }
    }
  }
}

/** @type {Record<string, string>} */
const XML_ESC = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" };

/** @param {string} s */
function escapeXmlText(s) {
  return s.replace(/[&<>"]/g, (c) => XML_ESC[c]);
}

/**
 * Recursively render any JS sample value as XML so "[object Object]" can never appear.
 * @param {any} val
 * @param {string} tag
 * @param {number} depth
 * @returns {string}
 */
function renderXmlValue(val, tag, depth) {
  const ind = "  ".repeat(depth);
  if (val === null || val === undefined || depth > 6) return `${ind}<${tag}/>`;
  if (Array.isArray(val)) {
    return val.length
      ? val
          .slice(0, 8)
          .map((item) => renderXmlValue(item, tag, depth))
          .join("\n")
      : `${ind}<${tag}/>`;
  }
  if (typeof val === "object" && !isRawJSONValue(val)) {
    const ks = Object.keys(val).slice(0, 24);
    if (!ks.length) return `${ind}<${tag}/>`;
    return `${ind}<${tag}>\n${ks.map((k) => renderXmlValue(val[k], k, depth + 1)).join("\n")}\n${ind}</${tag}>`;
  }
  const raw = isRawJSONValue(val) ? JSON.stringify(val) : String(val);
  return `${ind}<${tag}>${escapeXmlText(raw)}</${tag}>`;
}

/**
 * Collect merged object properties and required keys across $ref, allOf, and nested oneOf/anyOf.
 * @param {any} doc
 * @param {any} rawSchema
 * @param {Set<string>} seen
 * @param {number} [depth]
 * @returns {{ props: Record<string, any>, req: Set<string> }}
 */
function collectXmlMeta(doc, rawSchema, seen, depth = 0) {
  /** @type {Record<string, any>} */
  const props = {};
  /** @type {Set<string>} */
  const req = new Set();
  if (!rawSchema || typeof rawSchema !== "object" || depth > 8) return { props, req };
  if (typeof rawSchema.$ref === "string") {
    if (seen.has(rawSchema.$ref)) return { props, req };
    const t = resolveLocalPointer(doc, rawSchema.$ref);
    if (!t) return { props, req };
    const next = new Set(seen);
    next.add(rawSchema.$ref);
    return collectXmlMeta(doc, t, next, depth + 1);
  }
  /** @param {{ props: Record<string, any>, req: Set<string> }} sub */
  const merge = (sub) => {
    Object.assign(props, sub.props);
    for (const r of sub.req) req.add(r);
  };
  if (Array.isArray(rawSchema.allOf)) {
    for (const br of rawSchema.allOf) merge(collectXmlMeta(doc, br, seen, depth + 1));
  }
  if (rawSchema.properties && typeof rawSchema.properties === "object") {
    Object.assign(props, rawSchema.properties);
  }
  if (Array.isArray(rawSchema.required)) {
    for (const r of rawSchema.required) req.add(String(r));
  }
  const union = rawSchema.oneOf?.length
    ? rawSchema.oneOf
    : rawSchema.anyOf?.length
      ? rawSchema.anyOf
      : null;
  if (union) {
    const idx = Math.max(
      0,
      union.findIndex((/** @type {any} */ b) => b?.type !== "null"),
    );
    const chosen = union[idx] ?? union[0];
    const sub = collectXmlMeta(doc, chosen, seen, depth + 1);
    const excluded = rawSchema.oneOf?.length
      ? oneOfExcludedKeys(doc, rawSchema, union, idx)
      : new Set();
    for (const k of Object.keys(sub.props)) {
      if (!excluded.has(k)) props[k] = sub.props[k];
    }
    for (const r of sub.req) {
      if (!excluded.has(r)) req.add(r);
    }
  }
  return { props, req };
}

/**
 * @param {any} doc
 * @param {any} rawSchema
 * @param {string} tag
 * @param {number} [depth]
 * @param {Set<string>} [seen]
 * @returns {string}
 */
function buildXmlStub(doc, rawSchema, tag, depth = 0, seen = new Set()) {
  const ind = "  ".repeat(depth);
  if (!rawSchema || typeof rawSchema !== "object" || depth > 6) return `${ind}<${tag}/>`;
  if (typeof rawSchema.$ref === "string") {
    if (seen.has(rawSchema.$ref)) return `${ind}<!-- circular:${tag} -->`;
    const target = resolveLocalPointer(doc, rawSchema.$ref);
    if (!target) return `${ind}<${tag}/>`;
    const next = new Set(seen);
    next.add(rawSchema.$ref);
    return buildXmlStub(
      doc,
      target,
      rawSchema.xml?.name || (depth === 0 ? target.xml?.name : "") || tag,
      depth,
      next,
    );
  }

  const elTag = rawSchema.xml?.name || tag;
  const union = rawSchema.oneOf?.length
    ? rawSchema.oneOf
    : rawSchema.anyOf?.length
      ? rawSchema.anyOf
      : null;

  /** @type {Record<string, any>} */
  let props;
  /** @type {Set<string>} */
  let reqSet;
  if (union) {
    const idx = Math.max(
      0,
      union.findIndex((/** @type {any} */ b) => b?.type !== "null"),
    );
    const chosen = union[idx] ?? union[0];
    const parentMeta = collectXmlMeta(
      doc,
      { properties: rawSchema.properties, allOf: rawSchema.allOf, required: rawSchema.required },
      seen,
    );
    if (!Object.keys(parentMeta.props).length) return buildXmlStub(doc, chosen, elTag, depth, seen);
    const excluded = rawSchema.oneOf?.length
      ? oneOfExcludedKeys(doc, rawSchema, union, idx)
      : new Set();
    const chosenMeta = collectXmlMeta(doc, chosen, seen);
    props = { ...parentMeta.props, ...chosenMeta.props };
    reqSet = new Set([...parentMeta.req, ...chosenMeta.req]);
    for (const k of excluded) {
      delete props[k];
      reqSet.delete(k);
    }
  } else {
    if (
      rawSchema.type === "array" ||
      (Array.isArray(rawSchema.type) && rawSchema.type.includes("array")) ||
      (rawSchema.items && !rawSchema.properties)
    ) {
      const itemSchema = rawSchema.items || { type: "string" };
      if (rawSchema.xml?.wrapped) {
        return `${ind}<${elTag}>\n${buildXmlStub(doc, itemSchema, itemSchema?.xml?.name || elTag, depth + 1, seen)}\n${ind}</${elTag}>`;
      }
      return buildXmlStub(doc, itemSchema, elTag, depth, seen);
    }
    const meta = collectXmlMeta(doc, rawSchema, seen);
    props = meta.props;
    reqSet = meta.req;
  }

  const keys = Object.keys(props);
  if (keys.length) {
    /** @type {string[]} */
    const attrs = [];
    /** @type {string[]} */
    const kids = [];
    let textKey = "";
    for (const k of keys) {
      const ps = props[k];
      const rp = ps && typeof ps.$ref === "string" ? resolveLocalPointer(doc, ps.$ref) : null;
      const xm = ps?.xml || rp?.xml;
      if (xm?.attribute) {
        const av = buildSampleNode(doc, ps, depth + 1, seen);
        const astr =
          av === null || av === undefined || (typeof av === "object" && !isRawJSONValue(av))
            ? ""
            : String(isRawJSONValue(av) ? JSON.stringify(av) : av);
        attrs.push(`${xm.name || k}="${escapeXmlText(astr)}"`);
      } else if (xm?.nodeType === "text") {
        textKey = k;
      } else {
        kids.push(k);
      }
    }
    const attrStr = attrs.length ? ` ${attrs.join(" ")}` : "";
    if (!kids.length) {
      if (textKey) {
        const tv = buildSampleNode(doc, props[textKey], depth + 1, seen);
        const tstr =
          tv === null || tv === undefined || (typeof tv === "object" && !isRawJSONValue(tv))
            ? ""
            : String(isRawJSONValue(tv) ? JSON.stringify(tv) : tv);
        if (tstr) return `${ind}<${elTag}${attrStr}>${escapeXmlText(tstr)}</${elTag}>`;
      }
      return `${ind}<${elTag}${attrStr}/>`;
    }
    kids.sort((a, b) => Number(reqSet.has(b)) - Number(reqSet.has(a)));
    const body = kids
      .slice(0, 24)
      .map((k) => buildXmlStub(doc, props[k], k, depth + 1, seen))
      .join("\n");
    return `${ind}<${elTag}${attrStr}>\n${body}\n${ind}</${elTag}>`;
  }

  return renderXmlValue(buildSampleNode(doc, rawSchema, depth, seen), elTag, depth);
}

/**
 * @param {any} doc
 * @param {any} rawSchema
 * @param {string} contentType
 * @returns {string}
 */
export function synthesizeSampleText(doc, rawSchema, contentType) {
  if (!rawSchema) return "";
  if (/\bxml\b/i.test(contentType)) {
    const { schema, refName } = derefSchema(doc, rawSchema);
    const rootTag = schema?.xml?.name || refName || "Envelope";
    return buildXmlStub(doc, rawSchema, rootTag);
  }
  const sample = buildSampleNode(doc, rawSchema);
  return JSON.stringify(sample, null, 2);
}

/**
 * @param {any} doc
 * @param {any} rawSchema
 */
function schemaKind(doc, rawSchema) {
  const { schema } = unwrapNullable(doc, rawSchema, "");
  if (!schema || typeof schema !== "object") return "schema";
  if (Array.isArray(schema.enum)) return "enum";
  if (Array.isArray(schema.oneOf) || Array.isArray(schema.anyOf)) return "union";
  if (schema.properties || schema.type === "object" || Array.isArray(schema.allOf)) return "struct";
  if (schema.items || schema.type === "array") return "array";
  if (Array.isArray(schema.type)) {
    return schema.type.find((/** @type {string} */ t) => t !== "null") || "null";
  }
  return schema.type || "schema";
}

/** @param {any} schema */
function isExpandableSchema(schema) {
  if (!schema || typeof schema !== "object") return false;
  if (schema.properties && Object.keys(schema.properties).length > 0) return true;
  if (Array.isArray(schema.allOf) && schema.allOf.length > 0) return true;
  if (Array.isArray(schema.oneOf) && schema.oneOf.length > 0) return true;
  if (Array.isArray(schema.anyOf) && schema.anyOf.length > 0) return true;
  if (schema.items && typeof schema.items === "object") return true;
  return false;
}

/**
 * Collect all media entries from an OpenAPI content map, ordered with JSON/XML preferred first.
 * @param {Record<string, any> | undefined} contentMap
 * @param {string} contentPtr
 */
function collectMedia(contentMap, contentPtr) {
  if (!contentMap || typeof contentMap !== "object") return [];
  const keys = Object.keys(contentMap);
  if (keys.length === 0) return [];
  keys.sort((a, b) => {
    const score = (/** @type {string} */ ct) =>
      /application\/json/i.test(ct) ? 0 : /\bxml\b/i.test(ct) ? 1 : 2;
    const diff = score(a) - score(b);
    return diff !== 0 ? diff : cmpStr(a, b);
  });
  return keys.map((ct) => ({
    contentType: ct,
    rawSchema: contentMap[ct]?.schema ?? null,
    schemaPtr: contentPtr ? joinPtr(contentPtr, ct, "schema") : "",
  }));
}

/**
 * Build a lean OpenAPI 3.2.1-only Arena inside the Worker from canonical specText.
 * @param {string} specText
 */
export function buildArena(specText) {
  const doc = parseJSONPreservingBigInts(specText);
  if (!doc || typeof doc !== "object") {
    throw new Error("arena: normalized spec must be a JSON object");
  }

  /** @type {Array<{ id: string, url: string, summary: string }>} */
  const servers = (Array.isArray(doc.servers) ? doc.servers : []).map(
    (/** @type {any} */ s, /** @type {number} */ idx) => ({
      id: `server-${idx}`,
      url: String(s?.url || "/"),
      summary: String(s?.description || ""),
    }),
  );

  const schemaMap = doc.components?.schemas || {};
  const schemaNames = Object.keys(schemaMap).sort(cmpStr);
  /** @type {Map<string, number>} */
  const schemaIndexByName = new Map(schemaNames.map((n, i) => [n, i]));

  /** @param {string} name */
  const getSchemaIdx = (name) =>
    name && schemaIndexByName.has(name) ? (schemaIndexByName.get(name) ?? -1) : -1;

  /** @param {any} raw @param {string} p */
  const unwrapMetaAllOf = (raw, p) => {
    for (
      let i = 0;
      i < 4 &&
      raw &&
      Array.isArray(raw.allOf) &&
      raw.allOf.length === 1 &&
      !raw.properties &&
      !raw.type &&
      !raw.items &&
      !raw.enum;
      i++
    ) {
      raw = raw.allOf[0];
      p = p ? joinPtr(p, "allOf", "0") : "";
    }
    return { raw, p };
  };

  /**
   * Summarize a schema into postMessage-safe descriptors with lazy JSON-pointer drill-down targets.
   * @param {any} rawSchema
   * @param {string} pointer
   * @param {{ includeRootArrayItem?: boolean }} [opts]
   * @returns {any}
   */
  function summarizeSchema(rawSchema, pointer = "", opts = {}) {
    const m0 = unwrapMetaAllOf(rawSchema, pointer);
    const unwrapped = unwrapNullable(doc, m0.raw, m0.p);
    const { schema, refName, pointer: resolvedPtr, schemaName, nullable } = unwrapped;
    if (!schema || typeof schema !== "object") {
      return {
        name: refName || "",
        kind: "schema",
        nullable,
        pointer: resolvedPtr,
        schemaName,
        schemaIdx: getSchemaIdx(schemaName),
        description: "",
        minimum: "",
        maximum: "",
        pattern: "",
        enumValues: [],
        fields: [],
        totalFields: 0,
        truncatedCount: 0,
        arrayItem: null,
        mapValue: null,
        variants: [],
      };
    }

    /** @type {Set<string>} */
    const requiredSet = new Set(Array.isArray(schema.required) ? schema.required : []);
    /** @type {Array<{ key: string, prop: any, ptr: string }>} */
    const propEntries = [];
    /** @type {Map<string, number>} */
    const seenPropIdx = new Map();

    /** @param {Record<string, any> | undefined} propsObj @param {string} ownerPtr */
    const addProps = (propsObj, ownerPtr) => {
      if (!propsObj || typeof propsObj !== "object") return;
      for (const k of Object.keys(propsObj)) {
        const entry = {
          key: k,
          prop: propsObj[k],
          ptr: ownerPtr ? joinPtr(ownerPtr, "properties", k) : "",
        };
        if (seenPropIdx.has(k)) {
          propEntries[/** @type {number} */ (seenPropIdx.get(k))] = entry;
        } else {
          seenPropIdx.set(k, propEntries.length);
          propEntries.push(entry);
        }
      }
    };

    if (Array.isArray(schema.allOf)) {
      schema.allOf.forEach((/** @type {any} */ part, /** @type {number} */ idx) => {
        const partPtr = resolvedPtr ? joinPtr(resolvedPtr, "allOf", String(idx)) : "";
        const resolved = derefSchema(doc, part, partPtr);
        addProps(resolved.schema?.properties, resolved.pointer);
        if (Array.isArray(resolved.schema?.required)) {
          for (const r of resolved.schema.required) requiredSet.add(r);
        }
      });
    }
    addProps(schema.properties, resolvedPtr);

    const totalFields = propEntries.length;
    const truncatedCount = Math.max(0, totalFields - MAX_SUMMARY_FIELDS);

    const fields = propEntries.slice(0, MAX_SUMMARY_FIELDS).map(({ key, prop, ptr }) => {
      const mf = unwrapMetaAllOf(prop, ptr);
      const f = unwrapNullable(doc, mf.raw, mf.p);
      const fs = f.schema;
      const baseType = Array.isArray(fs?.type)
        ? fs.type.find((/** @type {string} */ t) => t !== "null") || "null"
        : fs?.type || (fs?.properties ? "object" : fs?.items ? "array" : "");

      let displayType = f.refName || String(baseType || "any");
      let expandPtr = "";
      let expandLabel = f.refName || key;
      let targetSchemaName = f.schemaName;

      if (baseType === "array" || fs?.items) {
        const itemRawPtr = f.pointer ? joinPtr(f.pointer, "items") : "";
        const item = unwrapNullable(doc, fs?.items, itemRawPtr);
        const itemBase = Array.isArray(item.schema?.type)
          ? item.schema.type.find((/** @type {string} */ t) => t !== "null") || "any"
          : item.schema?.type || (item.schema?.properties ? "object" : "any");
        const itemName = item.refName || String(itemBase);
        displayType = `array<${itemName}>`;
        if (item.pointer && (item.refName || isExpandableSchema(item.schema))) {
          expandPtr = item.pointer;
          expandLabel = item.refName || `${key}[]`;
          targetSchemaName = item.schemaName;
        }
      } else if (f.pointer && (f.refName || isExpandableSchema(fs))) {
        expandPtr = f.pointer;
        expandLabel = f.refName || key;
      }

      if (f.nullable && !displayType.includes("null")) {
        displayType = `${displayType} | null`;
      }

      return {
        name: key,
        type: displayType,
        format: fs?.format ? String(fs.format) : "",
        required: requiredSet.has(key),
        deprecated: Boolean(prop?.deprecated || fs?.deprecated),
        nullable: f.nullable,
        description: String(prop?.description || fs?.description || ""),
        minimum: rawBoundString(fs?.minimum) ?? "",
        maximum: rawBoundString(fs?.maximum) ?? "",
        pattern: fs?.pattern ? String(fs.pattern) : "",
        enumValues: Array.isArray(fs?.enum)
          ? fs.enum.map((/** @type {any} */ v) =>
              isRawJSONValue(v) ? JSON.stringify(v) : String(v),
            )
          : [],
        expandPtr,
        expandLabel,
        schemaName: targetSchemaName,
        schemaIdx: getSchemaIdx(targetSchemaName),
      };
    });

    const kind = schemaKind(doc, rawSchema);
    let arrayItem = null;
    if ((kind === "array" || schema.items) && schema.items && typeof schema.items === "object") {
      const itemPtr = resolvedPtr ? joinPtr(resolvedPtr, "items") : "";
      const item = unwrapNullable(doc, schema.items, itemPtr);
      const itemKind = schemaKind(doc, schema.items);
      const expandable = Boolean(item.pointer && (item.refName || isExpandableSchema(item.schema)));
      arrayItem = {
        label: item.refName || itemKind,
        kind: itemKind,
        nullable: item.nullable,
        expandPtr: expandable ? item.pointer : "",
        schemaName: item.schemaName,
        schemaIdx: getSchemaIdx(item.schemaName),
        summary:
          opts.includeRootArrayItem && expandable
            ? summarizeSchema(schema.items, itemPtr, { includeRootArrayItem: false })
            : null,
      };
    }

    /** @type {Array<{ label: string, kind: string, description: string, expandPtr: string, schemaName: string, schemaIdx: number }>} */
    const variants = [];
    const unionKey = Array.isArray(schema.oneOf)
      ? "oneOf"
      : Array.isArray(schema.anyOf)
        ? "anyOf"
        : "";
    if (unionKey && totalFields === 0) {
      schema[unionKey].forEach((/** @type {any} */ br, /** @type {number} */ idx) => {
        const brPtr = resolvedPtr ? joinPtr(resolvedPtr, unionKey, String(idx)) : "";
        const bd = derefSchema(doc, br, brPtr);
        const bk = schemaKind(doc, br);
        const expandable = Boolean(bd.pointer && (bd.refName || isExpandableSchema(bd.schema)));
        variants.push({
          label: bd.refName || String(bd.schema?.title || bk),
          kind: bk,
          description: String(bd.schema?.description || ""),
          expandPtr: expandable ? bd.pointer : "",
          schemaName: bd.schemaName,
          schemaIdx: getSchemaIdx(bd.schemaName),
        });
      });
    }

    /** @type {{ type: string, expandPtr: string, schemaName: string, schemaIdx: number } | null} */
    let mapValue = null;
    if (totalFields === 0 && !unionKey && kind === "object") {
      const ap = schema.additionalProperties;
      if (ap && typeof ap === "object") {
        const apPtr = resolvedPtr ? joinPtr(resolvedPtr, "additionalProperties") : "";
        const ad = unwrapNullable(doc, ap, apPtr);
        const ak = ad.refName || schemaKind(doc, ad.schema || ap);
        const expandable = Boolean(ad.pointer && (ad.refName || isExpandableSchema(ad.schema)));
        mapValue = {
          type: ad.nullable ? `${ak} | null` : ak,
          expandPtr: expandable ? ad.pointer : "",
          schemaName: ad.schemaName,
          schemaIdx: getSchemaIdx(ad.schemaName),
        };
      } else if (ap !== false) {
        mapValue = {
          type: "any",
          expandPtr: "",
          schemaName: "",
          schemaIdx: -1,
        };
      }
    }

    return {
      name: refName || "",
      kind,
      nullable,
      mapValue,
      pointer: resolvedPtr,
      schemaName,
      schemaIdx: getSchemaIdx(schemaName),
      description: schema.description ? String(schema.description) : "",
      minimum: rawBoundString(schema.minimum) ?? "",
      maximum: rawBoundString(schema.maximum) ?? "",
      pattern: schema.pattern ? String(schema.pattern) : "",
      enumValues: Array.isArray(schema.enum)
        ? schema.enum.map((/** @type {any} */ v) =>
            isRawJSONValue(v) ? JSON.stringify(v) : String(v),
          )
        : [],
      fields,
      totalFields,
      truncatedCount,
      arrayItem,
      variants,
      unionKind: unionKey,
    };
  }

  /** @type {any[]} */
  const operations = [];
  /** @type {any[]} */
  const webhooks = [];
  /** @type {Array<{ group: string, key: string, refKind: string, refIdx: number, badge: string, label: string, sub: string }>} */
  const rows = [];

  /**
   * @param {string} p
   * @param {string} method
   * @param {string} rawMethodKey
   * @param {boolean} isAdditional
   * @param {any} op
   * @param {any[]} pathParams
   * @param {"operation" | "webhook"} kind
   * @param {any[]} targetList
   * @param {string} group
   */
  const pushOp = (
    p,
    method,
    rawMethodKey,
    isAdditional,
    op,
    pathParams,
    kind,
    targetList,
    group,
  ) => {
    if (!op || typeof op !== "object") return;
    const rootBucket = kind === "webhook" ? "webhooks" : "paths";
    const opPtr = isAdditional
      ? joinPtr("#", rootBucket, p, "additionalOperations", rawMethodKey)
      : joinPtr("#", rootBucket, p, rawMethodKey);

    const opId = String(op.operationId || `${method}_${p}`);
    const mergedParams = [...pathParams, ...(Array.isArray(op.parameters) ? op.parameters : [])]
      .map((pr) => (pr?.$ref ? resolveLocalPointer(doc, pr.$ref) || pr : pr))
      .filter(Boolean);

    const reqBodyPtr = op.requestBody?.$ref ? op.requestBody.$ref : joinPtr(opPtr, "requestBody");
    const reqBody = op.requestBody?.$ref
      ? resolveLocalPointer(doc, op.requestBody.$ref) || op.requestBody
      : op.requestBody;
    const requestMedia = collectMedia(reqBody?.content, joinPtr(reqBodyPtr, "content"));
    const primaryReq = requestMedia[0] || { contentType: "", rawSchema: null, schemaPtr: "" };

    const respMap = op.responses || {};
    const responses = Object.keys(respMap)
      .sort(cmpStatus)
      .map((status) => {
        const respRef = respMap[status]?.$ref;
        const respPtr = respRef ? respRef : joinPtr(opPtr, "responses", status);
        const rawResp = respRef
          ? resolveLocalPointer(doc, respRef) || respMap[status]
          : respMap[status];
        const media = collectMedia(rawResp?.content, joinPtr(respPtr, "content"));
        const primary = media[0] || { contentType: "", rawSchema: null, schemaPtr: "" };
        const hdrMap = rawResp?.headers || {};
        const headers = Object.keys(hdrMap)
          .sort(cmpStr)
          .map((hName) => {
            const rawH = hdrMap[hName]?.$ref
              ? resolveLocalPointer(doc, hdrMap[hName].$ref) || hdrMap[hName]
              : hdrMap[hName];
            const hSchema = rawH?.schema ? derefSchema(doc, rawH.schema).schema : null;
            return {
              name: hName,
              required: Boolean(rawH?.required),
              deprecated: Boolean(rawH?.deprecated),
              type: String(hSchema?.type || "string"),
              description: String(rawH?.description || ""),
            };
          });
        return {
          status,
          description: String(rawResp?.description || ""),
          contentType: primary.contentType,
          rawSchema: primary.rawSchema,
          schemaPtr: primary.schemaPtr,
          media,
          headers,
        };
      });

    const security = Array.isArray(op.security)
      ? op.security
      : Array.isArray(doc.security)
        ? doc.security
        : [];
    const securityRequired =
      security.length > 0 &&
      !security.some((/** @type {Record<string, any>} */ r) => Object.keys(r || {}).length === 0);

    const entry = {
      id: opId,
      method,
      path: p,
      summary: String(op.summary || op.description || ""),
      deprecated: Boolean(op.deprecated),
      security,
      securityRequired,
      parameters: mergedParams,
      requestContentType: primaryReq.contentType,
      requestRequired: Boolean(reqBody?.required),
      requestRawSchema: primaryReq.rawSchema,
      requestSchemaPtr: primaryReq.schemaPtr,
      requestMedia,
      responses,
      xSoap: op["x-soap"] || null,
    };
    const idx = targetList.length;
    targetList.push(entry);
    rows.push({
      group,
      key: `${kind}:${idx}`,
      refKind: kind,
      refIdx: idx,
      badge: kind === "webhook" ? "hook" : method,
      label: kind === "webhook" ? opId : p,
      sub: kind === "webhook" ? `${method.toUpperCase()} · ${entry.summary}` : opId,
    });
  };

  /**
   * @param {Record<string, any> | undefined} bucket
   * @param {"operation" | "webhook"} kind
   * @param {any[]} targetList
   * @param {string} group
   */
  const collectOps = (bucket, kind, targetList, group) => {
    if (!bucket || typeof bucket !== "object") return;
    for (const p of Object.keys(bucket).sort(cmpStr)) {
      const pi = bucket[p];
      if (!pi || typeof pi !== "object") continue;
      const pathParams = Array.isArray(pi.parameters) ? pi.parameters : [];
      for (const method of HTTP_METHODS) {
        pushOp(p, method, method, false, pi[method], pathParams, kind, targetList, group);
      }
      if (pi.additionalOperations && typeof pi.additionalOperations === "object") {
        for (const customMethod of Object.keys(pi.additionalOperations).sort(cmpStr)) {
          const normMethod = customMethod.trim().toLowerCase();
          if (!normMethod) continue;
          pushOp(
            p,
            normMethod,
            customMethod,
            true,
            pi.additionalOperations[customMethod],
            pathParams,
            kind,
            targetList,
            group,
          );
        }
      }
    }
  };

  collectOps(doc.paths, "operation", operations, "operations");
  collectOps(doc.webhooks, "webhook", webhooks, "webhooks");

  schemaNames.forEach((name, idx) => {
    const kind = schemaKind(doc, schemaMap[name]);
    rows.push({
      group: "schemas",
      key: `schema:${name}`,
      refKind: "schema",
      refIdx: idx,
      badge: kind,
      label: name,
      sub: String(schemaMap[name]?.description || ""),
    });
  });

  const authMap = doc.components?.securitySchemes || {};
  const authNames = Object.keys(authMap).sort(cmpStr);
  const authList = authNames.map((name, idx) => {
    const sch = authMap[name] || {};
    rows.push({
      group: "auth",
      key: `auth:${name}`,
      refKind: "auth",
      refIdx: idx,
      badge: "auth",
      label: name,
      sub: String(sch.type || ""),
    });
    return {
      name,
      type: String(sch.type || ""),
      scheme: String(sch.scheme || ""),
      in: String(sch.in || ""),
      paramName: String(sch.name || ""),
      description: String(sch.description || ""),
    };
  });

  servers.forEach((srv, idx) => {
    rows.push({
      group: "endpoints",
      key: `srv:${idx}`,
      refKind: "endpoint",
      refIdx: idx,
      badge: "srv",
      label: srv.url,
      sub: srv.summary,
    });
  });

  /**
   * @param {{ group?: string, query?: string, offset?: number, limit?: number }} [q]
   */
  function queryRows(q = {}) {
    const group = q.group || "all";
    const base = group === "all" ? rows : rows.filter((r) => r.group === group);
    const tokens = String(q.query || "")
      .trim()
      .toLowerCase()
      .split(/\s+/)
      .filter(Boolean);
    const filtered =
      tokens.length === 0
        ? base
        : base.filter((r) => {
            const hay = `${r.badge} ${r.label} ${r.sub}`.toLowerCase();
            return tokens.every((t) => hay.includes(t));
          });
    const offset = q.offset ?? 0;
    const limit = q.limit ?? 80;
    return {
      total: filtered.length,
      offset,
      rows: filtered.slice(offset, offset + limit),
    };
  }

  /**
   * @param {string} refKind
   * @param {number} refIdx
   */
  function inspect(refKind, refIdx) {
    if (refKind === "endpoint") return { kind: "endpoint", data: servers[refIdx] || null };
    if (refKind === "auth") return { kind: "auth", data: authList[refIdx] || null };
    if (refKind === "schema") {
      const name = schemaNames[refIdx];
      if (!name) return { kind: "schema", data: null };
      const raw = schemaMap[name];
      const ptr = joinPtr("#", "components", "schemas", name);
      return {
        kind: "schema",
        idx: refIdx,
        data: {
          ...summarizeSchema(raw, ptr, { includeRootArrayItem: true }),
          name,
          sampleText: synthesizeSampleText(doc, raw, "application/json"),
        },
      };
    }
    const list = refKind === "webhook" ? webhooks : operations;
    const op = list[refIdx];
    if (!op) return { kind: refKind, data: null };
    const reqMedia = op.requestMedia.map((/** @type {any} */ m) => ({
      contentType: m.contentType,
      schema: m.rawSchema
        ? summarizeSchema(m.rawSchema, m.schemaPtr, { includeRootArrayItem: true })
        : null,
      sampleText: m.rawSchema ? synthesizeSampleText(doc, m.rawSchema, m.contentType) : "",
    }));
    const firstReq = reqMedia[0] || null;
    return {
      kind: refKind,
      idx: refIdx,
      data: {
        id: op.id,
        method: op.method,
        path: op.path,
        summary: op.summary,
        deprecated: op.deprecated,
        xSoap: op.xSoap,
        serverUrl: servers[0]?.url || "https://api.example.test",
        servers,
        securityRequired: op.securityRequired,
        securitySchemes: Array.from(
          new Set(
            op.security.flatMap((/** @type {Record<string, any>} */ reqObj) =>
              Object.keys(reqObj || {}),
            ),
          ),
        )
          .map((/** @type {string} */ name) => authList.find((a) => a.name === name))
          .filter(Boolean),
        parameters: op.parameters.map((/** @type {any} */ p) => ({
          name: String(p.name || ""),
          in: String(p.in || "query"),
          required: Boolean(p.required),
          deprecated: Boolean(p.deprecated),
          type: String(p.schema?.type || "string"),
          format: String(p.schema?.format || ""),
          description: String(p.description || ""),
          defaultText: p.schema?.default !== undefined ? String(p.schema.default) : "",
        })),
        requestContentType: firstReq?.contentType || "",
        requestRequired: op.requestRequired,
        requestSchema: firstReq?.schema || null,
        requestSampleText: firstReq?.sampleText || "",
        requestMedia: reqMedia,
        responses: op.responses.map((/** @type {any} */ r) => {
          const media = r.media.map((/** @type {any} */ m) => ({
            contentType: m.contentType,
            schema: m.rawSchema
              ? summarizeSchema(m.rawSchema, m.schemaPtr, { includeRootArrayItem: true })
              : null,
            sampleText: m.rawSchema ? synthesizeSampleText(doc, m.rawSchema, m.contentType) : "",
          }));
          const first = media[0] || null;
          return {
            status: r.status,
            description: r.description,
            headers: r.headers,
            contentType: first?.contentType || "",
            schema: first?.schema || null,
            sampleText: first?.sampleText || "",
            media,
          };
        }),
      },
    };
  }

  /** @param {string} pointer */
  function inspectPointer(pointer) {
    const raw = resolveLocalPointer(doc, pointer);
    if (!raw || typeof raw !== "object") {
      throw new Error(`Schema pointer not found: ${pointer}`);
    }
    return summarizeSchema(raw, pointer, { includeRootArrayItem: false });
  }

  return {
    doc,
    protocol: `openapi@${String(doc.openapi || "3.2.1")}`,
    info: {
      title: String(doc.info?.title || "Untitled API"),
      version: String(doc.info?.version || "0.0.0"),
      description: String(doc.info?.description || ""),
    },
    counts: {
      endpoints: servers.length,
      operations: operations.length,
      webhooks: webhooks.length,
      schemas: schemaNames.length,
      auth: authList.length,
    },
    servers,
    operations,
    webhooks,
    schemaNames,
    authList,
    queryRows,
    inspect,
    inspectPointer,
  };
}
