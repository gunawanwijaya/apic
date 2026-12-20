// @ts-check

import { parseJSONPreservingBigInts } from "../../../src/apic.js";
import { isRawJSONValue, rawBoundString } from "./json_span.js";

const HTTP_METHODS = ["get", "put", "post", "delete", "options", "head", "patch", "trace", "query"];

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

/**
 * Dereference local $ref chain with cycle guard.
 * @param {any} doc
 * @param {any} schema
 * @returns {{ schema: any, refName: string }}
 */
export function derefSchema(doc, schema) {
  let cur = schema;
  let refName = "";
  const seen = new Set();
  while (cur && typeof cur === "object" && typeof cur.$ref === "string") {
    if (seen.has(cur.$ref)) break;
    seen.add(cur.$ref);
    const tail = cur.$ref.split("/").pop() || "";
    if (tail) refName = tail;
    const next = resolveLocalPointer(doc, cur.$ref);
    if (!next) break;
    cur = next;
  }
  return { schema: cur, refName };
}

/**
 * @param {any} doc
 * @param {any} rawSchema
 * @param {number} depth
 * @param {Set<string>} seen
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
    return buildSampleNode(doc, rawSchema.oneOf[0], depth + 1, seen);
  }
  if (Array.isArray(rawSchema.anyOf) && rawSchema.anyOf.length > 0) {
    return buildSampleNode(doc, rawSchema.anyOf[0], depth + 1, seen);
  }
  if (Array.isArray(rawSchema.allOf) && rawSchema.allOf.length > 0) {
    /** @type {Record<string, any>} */
    const merged = {};
    for (const branch of rawSchema.allOf) {
      const val = buildSampleNode(doc, branch, depth + 1, seen);
      if (val && typeof val === "object" && !Array.isArray(val) && !isRawJSONValue(val)) {
        Object.assign(merged, val);
      }
    }
    return merged;
  }

  const rawType = Array.isArray(rawSchema.type)
    ? rawSchema.type.find((/** @type {string} */ t) => t !== "null") || "null"
    : rawSchema.type || (rawSchema.properties ? "object" : rawSchema.items ? "array" : "string");

  switch (rawType) {
    case "object": {
      /** @type {Record<string, any>} */
      const obj = {};
      const props = rawSchema.properties || {};
      const keys = Object.keys(props);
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
        default:
          return "string";
      }
    }
  }
}

/**
 * @param {any} doc
 * @param {any} rawSchema
 * @param {string} tag
 * @param {number} depth
 * @param {Set<string>} seen
 * @returns {string}
 */
function buildXmlStub(doc, rawSchema, tag, depth = 0, seen = new Set()) {
  const indent = "  ".repeat(depth);
  if (!rawSchema || typeof rawSchema !== "object" || depth > 5) {
    return `${indent}<${tag}/>`;
  }
  if (typeof rawSchema.$ref === "string") {
    if (seen.has(rawSchema.$ref)) return `${indent}<!-- circular:${tag} -->`;
    const target = resolveLocalPointer(doc, rawSchema.$ref);
    if (!target) return `${indent}<${tag}/>`;
    const next = new Set(seen);
    next.add(rawSchema.$ref);
    const xmlTag = target.xml?.name || tag;
    return buildXmlStub(doc, target, xmlTag, depth, next);
  }
  const elTag = rawSchema.xml?.name || tag;
  const props = rawSchema.properties || {};
  const keys = Object.keys(props);
  if (keys.length === 0) {
    const sample = buildSampleNode(doc, rawSchema, depth, seen);
    const text =
      sample === null ? "" : String(isRawJSONValue(sample) ? JSON.stringify(sample) : sample);
    return `${indent}<${elTag}>${text}</${elTag}>`;
  }
  const children = keys
    .slice(0, 24)
    .map((k) => buildXmlStub(doc, props[k], k, depth + 1, seen))
    .join("\n");
  return `${indent}<${elTag}>\n${children}\n${indent}</${elTag}>`;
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
  const { schema } = derefSchema(doc, rawSchema);
  if (!schema || typeof schema !== "object") return "schema";
  if (Array.isArray(schema.enum)) return "enum";
  if (Array.isArray(schema.oneOf) || Array.isArray(schema.anyOf)) return "union";
  if (schema.properties || schema.type === "object" || Array.isArray(schema.allOf)) return "struct";
  return Array.isArray(schema.type) ? schema.type.join("|") : schema.type || "schema";
}

/**
 * Summarize a schema into plain postMessage-safe field descriptors (exact string bounds).
 * @param {any} doc
 * @param {any} rawSchema
 */
function summarizeSchemaFields(doc, rawSchema) {
  const { schema, refName } = derefSchema(doc, rawSchema);
  if (!schema || typeof schema !== "object") return { name: refName, kind: "schema", fields: [] };
  /** @type {Set<string>} */
  const requiredSet = new Set(Array.isArray(schema.required) ? schema.required : []);
  /** @type {Record<string, any>} */
  const props = {};
  if (Array.isArray(schema.allOf)) {
    for (const part of schema.allOf) {
      const resolved = derefSchema(doc, part).schema;
      if (resolved?.properties) Object.assign(props, resolved.properties);
      if (Array.isArray(resolved?.required)) {
        for (const r of resolved.required) requiredSet.add(r);
      }
    }
  }
  if (schema.properties) Object.assign(props, schema.properties);
  const fields = Object.keys(props)
    .slice(0, 64)
    .map((key) => {
      const p = props[key];
      const d = derefSchema(doc, p);
      const t = Array.isArray(d.schema?.type)
        ? d.schema.type.join(" | ")
        : d.schema?.type || (d.refName ? d.refName : "any");
      return {
        name: key,
        type: d.refName ? d.refName : String(t),
        format: d.schema?.format ? String(d.schema.format) : "",
        required: requiredSet.has(key),
        deprecated: Boolean(p?.deprecated || d.schema?.deprecated),
        minimum: rawBoundString(d.schema?.minimum) ?? "",
        maximum: rawBoundString(d.schema?.maximum) ?? "",
        pattern: d.schema?.pattern ? String(d.schema.pattern) : "",
        enumValues: Array.isArray(d.schema?.enum)
          ? d.schema.enum.map((/** @type {any} */ v) =>
              isRawJSONValue(v) ? JSON.stringify(v) : String(v),
            )
          : [],
      };
    });
  return {
    name: refName || "",
    kind: schemaKind(doc, rawSchema),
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
  };
}

/**
 * Pick the primary media entry from an OpenAPI content map.
 * @param {Record<string, any> | undefined} contentMap
 */
function pickMedia(contentMap) {
  if (!contentMap || typeof contentMap !== "object") return { contentType: "", schema: null };
  const keys = Object.keys(contentMap);
  if (keys.length === 0) return { contentType: "", schema: null };
  const jsonKey = keys.find((k) => /application\/json/i.test(k));
  const xmlKey = keys.find((k) => /\bxml\b/i.test(k));
  const chosen = jsonKey ?? xmlKey ?? keys[0];
  return { contentType: chosen, schema: contentMap[chosen]?.schema ?? null };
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

  /** @type {any[]} */
  const operations = [];
  /** @type {any[]} */
  const webhooks = [];
  /** @type {Array<{ group: string, key: string, refKind: string, refIdx: number, badge: string, label: string, sub: string }>} */
  const rows = [];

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
        const op = pi[method];
        if (!op || typeof op !== "object") continue;
        const opId = String(op.operationId || `${method}_${p}`);
        const mergedParams = [...pathParams, ...(Array.isArray(op.parameters) ? op.parameters : [])]
          .map((pr) => (pr?.$ref ? resolveLocalPointer(doc, pr.$ref) || pr : pr))
          .filter(Boolean);
        const reqBody = op.requestBody?.$ref
          ? resolveLocalPointer(doc, op.requestBody.$ref) || op.requestBody
          : op.requestBody;
        const reqMedia = pickMedia(reqBody?.content);
        const respMap = op.responses || {};
        const responses = Object.keys(respMap)
          .sort(cmpStatus)
          .map((status) => {
            const rawResp = respMap[status]?.$ref
              ? resolveLocalPointer(doc, respMap[status].$ref) || respMap[status]
              : respMap[status];
            const media = pickMedia(rawResp?.content);
            return {
              status,
              description: String(rawResp?.description || ""),
              contentType: media.contentType,
              rawSchema: media.schema,
            };
          });
        const entry = {
          id: opId,
          method,
          path: p,
          summary: String(op.summary || op.description || ""),
          deprecated: Boolean(op.deprecated),
          security: Array.isArray(op.security)
            ? op.security
            : Array.isArray(doc.security)
              ? doc.security
              : [],
          parameters: mergedParams,
          requestContentType: reqMedia.contentType,
          requestRequired: Boolean(reqBody?.required),
          requestRawSchema: reqMedia.schema,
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
      }
    }
  };

  collectOps(doc.paths, "operation", operations, "operations");
  collectOps(doc.webhooks, "webhook", webhooks, "webhooks");

  const schemaMap = doc.components?.schemas || {};
  const schemaNames = Object.keys(schemaMap).sort(cmpStr);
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
      return {
        kind: "schema",
        data: {
          ...summarizeSchemaFields(doc, raw),
          name,
          sampleText: synthesizeSampleText(doc, raw, "application/json"),
        },
      };
    }
    const list = refKind === "webhook" ? webhooks : operations;
    const op = list[refIdx];
    if (!op) return { kind: refKind, data: null };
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
        securitySchemes: op.security
          .flatMap((/** @type {Record<string, any>} */ reqObj) => Object.keys(reqObj || {}))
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
        requestContentType: op.requestContentType,
        requestRequired: op.requestRequired,
        requestSchema: op.requestRawSchema ? summarizeSchemaFields(doc, op.requestRawSchema) : null,
        requestSampleText: op.requestRawSchema
          ? synthesizeSampleText(doc, op.requestRawSchema, op.requestContentType)
          : "",
        responses: op.responses.map((/** @type {any} */ r) => ({
          status: r.status,
          description: r.description,
          contentType: r.contentType,
          schema: r.rawSchema ? summarizeSchemaFields(doc, r.rawSchema) : null,
          sampleText: r.rawSchema ? synthesizeSampleText(doc, r.rawSchema, r.contentType) : "",
        })),
      },
    };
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
  };
}
