import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

import { createInspectorEngine } from "../src/worker/index.js";
import { parseJsonWithSpans } from "../src/worker/json_span.js";
import { formatApicCLI, formatWireSnippets } from "../src/worker/snippets.js";
import { validateXmlPayload } from "../src/worker/validate.js";
import { crc32, unpackZip } from "../src/worker/zip.js";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../../..");

/**
 * Minimal ZIP builder for unit tests (supports STORE=0, DEFLATE=8, custom flags/modes/CRC).
 * @param {Array<{ name: string, body: string | Uint8Array, method?: number, flags?: number, unixMode?: number, badCrc?: boolean, fakeUncompSize?: number }>} entries
 */
async function buildTestZip(entries) {
  const enc = new TextEncoder();
  /** @type {Uint8Array[]} */
  const locals = [];
  /** @type {Uint8Array[]} */
  const cds = [];
  let offset = 0;

  for (const e of entries) {
    const raw = typeof e.body === "string" ? enc.encode(e.body) : e.body;
    const method = e.method ?? 0;
    const flags = (e.flags ?? 0) | 0x0800;
    const crc = e.badCrc ? (crc32(raw) ^ 1) >>> 0 : crc32(raw);

    let comp = raw;
    if (method === 8) {
      const owned = new Uint8Array(raw.byteLength);
      owned.set(raw);
      const cs = new Blob([owned]).stream().pipeThrough(new CompressionStream("deflate-raw"));
      comp = new Uint8Array(await new Response(cs).arrayBuffer());
    }
    const nameBytes = enc.encode(e.name);
    const local = new Uint8Array(30 + nameBytes.byteLength + comp.byteLength);
    const lv = new DataView(local.buffer);
    lv.setUint32(0, 0x04034b50, true);
    lv.setUint16(4, 20, true);
    lv.setUint16(6, flags, true);
    lv.setUint16(8, method, true);
    lv.setUint32(14, crc, true);
    lv.setUint32(18, comp.byteLength, true);
    lv.setUint32(22, e.fakeUncompSize ?? raw.byteLength, true);
    lv.setUint16(26, nameBytes.byteLength, true);
    local.set(nameBytes, 30);
    local.set(comp, 30 + nameBytes.byteLength);
    locals.push(local);

    const cd = new Uint8Array(46 + nameBytes.byteLength);
    const cv = new DataView(cd.buffer);
    cv.setUint32(0, 0x02014b50, true);
    cv.setUint16(4, 0x0314, true);
    cv.setUint16(6, 20, true);
    cv.setUint16(8, flags, true);
    cv.setUint16(10, method, true);
    cv.setUint32(16, crc, true);
    cv.setUint32(20, comp.byteLength, true);
    cv.setUint32(24, e.fakeUncompSize ?? raw.byteLength, true);
    cv.setUint16(28, nameBytes.byteLength, true);
    cv.setUint32(38, ((e.unixMode ?? 0o100644) << 16) >>> 0, true);
    cv.setUint32(42, offset, true);
    cd.set(nameBytes, 46);
    cds.push(cd);

    offset += local.byteLength;
  }

  const cdOffset = offset;
  const cdSize = cds.reduce((s, b) => s + b.byteLength, 0);
  const eocd = new Uint8Array(22);
  const ev = new DataView(eocd.buffer);
  ev.setUint32(0, 0x06054b50, true);
  ev.setUint16(8, entries.length, true);
  ev.setUint16(10, entries.length, true);
  ev.setUint32(12, cdSize, true);
  ev.setUint32(16, cdOffset, true);

  const out = new Uint8Array(cdOffset + cdSize + 22);
  let pos = 0;
  for (const part of [...locals, ...cds, eocd]) {
    out.set(part, pos);
    pos += part.byteLength;
  }
  return out;
}

test("zip unpacker handles STORE/DEFLATE, root stripping, and rejects attacks", async () => {
  const goodZip = await buildTestZip([
    { name: "ROOT_DIR/a.xsd", body: "<schema/>", method: 0 },
    { name: "ROOT_DIR/sub/b.xsd", body: "hello ".repeat(200), method: 8 },
    { name: "__MACOSX/._a.xsd", body: "junk", method: 0 },
  ]);
  const files = await unpackZip(goodZip);
  assert.deepEqual(
    files.map((f) => f.path),
    ["a.xsd", "sub/b.xsd"],
  );
  assert.equal(new TextDecoder().decode(files[1].bytes), "hello ".repeat(200));

  // Zip-slip rejection
  const slipZip = await buildTestZip([{ name: "../evil.xsd", body: "x" }]);
  await assert.rejects(() => unpackZip(slipZip), /escapes root|relative/);

  // Zip-bomb streaming cap (spoofed uncompSize = 4)
  const bombZip = await buildTestZip([
    { name: "bomb.txt", body: "A".repeat(4096), method: 8, fakeUncompSize: 4 },
  ]);
  await assert.rejects(() => unpackZip(bombZip, { maxFileBytes: 128 }), /exceeds 128/);

  // Encrypted, bad CRC, symlink, unsupported method
  const encZip = await buildTestZip([{ name: "secret.txt", body: "x", flags: 0x0001 }]);
  await assert.rejects(() => unpackZip(encZip), /encrypted/);

  const badCrcZip = await buildTestZip([{ name: "bad.txt", body: "abc", badCrc: true }]);
  await assert.rejects(() => unpackZip(badCrcZip), /CRC-32/);

  const symZip = await buildTestZip([{ name: "link", body: "/etc/passwd", unixMode: 0o120777 }]);
  await assert.rejects(() => unpackZip(symZip), /symlink/);

  const bzip = await buildTestZip([{ name: "bz.txt", body: "abc", method: 12 }]);
  await assert.rejects(() => unpackZip(bzip), /unsupported compression/);
});

test("json_span preserves exact offsets and >53-bit BigInt literals", () => {
  const raw = '{\n  "currency": "IDR",\n  "amount": 9999999999999999,\n  "amount": 1\n}';
  const res = parseJsonWithSpans(raw);
  assert.equal(res.error, null);
  assert.equal(res.value?.kind, "object");
  const amt = res.value.props.get("amount");
  assert.equal(amt?.value.kind, "number");
  assert.equal(res.value.dupes.length, 1);
  assert.equal(raw.slice(res.value.dupes[0].keyStart, res.value.dupes[0].keyEnd), '"amount"');

  const big = parseJsonWithSpans('{"max":9999999999999999}');
  assert.equal(big.value?.kind, "object");
  const maxNode = big.value.props.get("max")?.value;
  assert.equal(maxNode?.kind, "number");
  assert.equal(maxNode.intVal, 9999999999999999n);
});

test("XML check and raw-string wire snippets preserve >53-bit integers", () => {
  assert.equal(validateXmlPayload("<Envelope><Body/></Envelope>").length, 0);
  assert.match(validateXmlPayload("<Envelope></Wrong>")[0].msg, /Mismatched/);
  assert.match(validateXmlPayload("<Envelope><Open>")[0].msg, /Unclosed/);

  const rawBody = '{"max": 9999999999999999, "note": "it\'s exact"}';
  const snips = formatWireSnippets({
    method: "post",
    serverUrl: "https://api.example.test",
    path: "/orders/{id}",
    parameters: [
      { name: "id", in: "path" },
      { name: "dry", in: "query" },
      { name: "X-Key", in: "header" },
    ],
    paramValues: { id: "ord/1", dry: "1", "X-Key": "k" },
    authHeader: { name: "Authorization", value: "Bearer tok" },
    contentType: "application/json",
    bodyText: rawBody,
  });
  assert.ok(snips.http.includes("/orders/ord%2F1?dry=1 HTTP/1.1"));
  assert.ok(snips.http.includes("9999999999999999"));
  assert.ok(snips.curl.includes("9999999999999999"));
  assert.ok(snips.fetch.includes("9999999999999999"));

  // BigInt body stays a raw template literal in fetch() (never rounded by JS literal parser)
  assert.ok(!snips.fetch.includes("JSON.stringify("));

  // Safe-integer JSON body emits readable JSON.stringify({...}) in fetch() and preserves relative server URLs in HTTP
  const safeSnips = formatWireSnippets({
    method: "put",
    serverUrl: "/api/v3",
    path: "/pet",
    contentType: "application/json",
    bodyText: '{"id":10,"name":"doggie"}',
  });
  assert.ok(safeSnips.http.includes("PUT /api/v3/pet HTTP/1.1"));
  assert.ok(safeSnips.fetch.includes("JSON.stringify({"));

  const qSnips = formatWireSnippets({
    method: "get",
    serverUrl: "https://api.example.test",
    path: "/items",
    parameters: [
      { name: "rawQs", in: "querystring" },
      { name: "session", in: "cookie" },
    ],
    paramValues: { rawQs: "?filter=a:1&sort=-id", session: "s_9" },
    authQuery: { name: "api_key", value: "k_123" },
    authCookie: { name: "auth_tok", value: "t_7" },
  });
  assert.ok(qSnips.http.includes("/items?filter=a:1&sort=-id&api_key=k_123 HTTP/1.1"));
  assert.ok(qSnips.http.includes("Cookie: auth_tok=t_7; session=s_9"));
  assert.ok(qSnips.curl.includes("api_key=k_123"));
  assert.ok(qSnips.fetch.includes("api_key=k_123"));

  const cli = formatApicCLI({
    entryPath: "api.wsdl",
    partial: true,
    methods: ["opA"],
    hasExternalRefs: true,
  });
  assert.ok(cli.convert.includes("-partial -graph dag.json"));
  assert.ok(cli.generate.includes("-methods 'opA'"));
});

test("inspector engine handles strict fail-closed DAG, 4 recovery actions, BigInt validation, and ICCP zip", async (t) => {
  const wasmPath = path.join(repoRoot, ".cache/exert/bin/apic.wasm");
  if (!fs.existsSync(wasmPath)) {
    if (process.env.CI) assert.fail("apic.wasm missing in CI");
    t.skip("apic.wasm not built yet");
    return;
  }

  const memStore = new Map();
  const engine = createInspectorEngine({
    wasmSource: fs.readFileSync(wasmPath),
    storage: {
      load: async () => Array.from(memStore.entries()),
      save: async (k, b) => {
        memStore.set(k, b);
      },
      remove: async (k) => {
        memStore.delete(k);
      },
      clear: async () => {
        memStore.clear();
      },
    },
  });
  const initInfo = await engine.init();
  assert.equal(initInfo.version.abi, 2);

  const fragWSDL = `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/v2" xmlns:cmn="http://ex.test/cmn">
  <xs:import namespace="http://ex.test/cmn" schemaLocation="Common.xsd"/>
  <xs:complexType name="Broken"><xs:sequence><xs:element name="m" type="cmn:Money"/></xs:sequence></xs:complexType>
  <xs:complexType name="Healthy"><xs:sequence><xs:element name="id" type="xs:string"/></xs:sequence></xs:complexType>
</xs:schema>`;
  const commonXSD = `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/cmn">
  <xs:simpleType name="Money"><xs:restriction base="xs:integer"><xs:maxInclusive value="9999999999999999"/></xs:restriction></xs:simpleType>
</xs:schema>`;

  // 1. Strict mode fails closed without leaking pruned spec, while returning full failure DAG
  const miss = await engine.loadText("svc/frag.xsd", fragWSDL, { mode: "strict" });
  assert.equal(miss.status, "missing");
  assert.equal(miss.specText, "");
  assert.deepEqual(miss.missing, ["svc/Common.xsd"]);
  assert.ok(miss.graph.nodes.length >= 2);

  // 2. Skip & continue partial keeps Healthy and prunes Broken
  const part = await engine.skipAndPartial("svc/Common.xsd");
  assert.equal(part?.status, "partial");
  assert.equal(part?.summary?.counts.schemas, 1);

  // 3. Manual alias mapping heals mismatched folder prefix
  await engine.addFiles([{ path: "alt/Common.xsd", content: commonXSD }]);
  const beforeAlias = await engine.loadEntry("svc/frag.xsd", { mode: "strict" });
  assert.equal(beforeAlias.status, "missing");
  assert.deepEqual(beforeAlias.suggestions["svc/Common.xsd"], ["alt/Common.xsd"]);
  const healedByAlias = await engine.mapAliasAndReload("svc/Common.xsd", "alt/Common.xsd");
  assert.equal(healedByAlias?.status, "ok");
  assert.equal(healedByAlias?.summary?.counts.schemas, 3);

  // 4. Inline paste recovery heals directly
  await engine.vfs.clear();
  await engine.loadText("inline/frag.xsd", fragWSDL, { mode: "strict" });
  const healedInline = await engine.pasteInlineAndReload("inline/Common.xsd", commonXSD);
  assert.equal(healedInline?.status, "ok");

  // 5. Exact BigInt validation via composer
  const precisionSpec = `{"openapi":"3.2.1","info":{"title":"Big","version":"1"},"servers":[{"url":"https://api.test"}],"paths":{"/pay":{"post":{"operationId":"pay","requestBody":{"required":true,"content":{"application/json":{"schema":{"type":"object","required":["amount"],"properties":{"amount":{"type":"integer","maximum":9999999999999999}}}}}},"responses":{"200":{"description":"ok"}}}}}}`;
  const loaded = await engine.loadText("big.json", precisionSpec, { mode: "strict" });
  assert.equal(loaded.status, "ok");
  const okEval = engine.evaluateComposer({
    opIdx: 0,
    bodyText: '{"amount":9999999999999999}',
  });
  assert.equal(okEval.validation.ok, true);
  const badEval = engine.evaluateComposer({
    opIdx: 0,
    bodyText: '{"amount":10000000000000000}',
  });
  assert.equal(badEval.validation.ok, false);
  assert.match(badEval.validation.bodyIssues[0].msg, /<= 9999999999999999/);

  // 6. Real ICCP test from cached zip OR extracted directory (no silent local skip)
  const iccpZip = path.join(repoRoot, ".cache/corpus/ICCP_WSDL_XSD.zip");
  const iccpDir = path.join(repoRoot, ".cache/corpus/ICCP_WSDL_XSD");
  if (fs.existsSync(iccpZip)) {
    await engine.clearWorkspace();
    const unpacked = await engine.addZip(fs.readFileSync(iccpZip));
    assert.ok(unpacked.added.includes("Feb24_ICCP_WSDL-XSD/PurchaseControl.wsdl"));
    const strictIccp = await engine.loadEntry("Feb24_ICCP_WSDL-XSD/PurchaseControl.wsdl", {
      mode: "strict",
    });
    assert.equal(strictIccp.status, "ok");
    assert.ok(strictIccp.specText.includes('"maximum":9999999999999999'));
  } else if (fs.existsSync(iccpDir)) {
    /** @param {string} dir @returns {Array<{ name: string, body: Uint8Array, method: number }>} */
    const walk = (dir) => {
      /** @type {Array<{ name: string, body: Uint8Array, method: number }>} */
      const out = [];
      for (const ent of fs.readdirSync(dir, { withFileTypes: true })) {
        if (ent.name === ".DS_Store") continue;
        const full = path.join(dir, ent.name);
        if (ent.isDirectory()) out.push(...walk(full));
        else {
          const rel = path.relative(iccpDir, full).split(path.sep).join("/");
          out.push({ name: `ICCP_WSDL_XSD/${rel}`, body: fs.readFileSync(full), method: 8 });
        }
      }
      return out;
    };
    const packed = await buildTestZip(walk(iccpDir));
    await engine.clearWorkspace();
    const unpacked = await engine.addZip(packed);
    assert.ok(unpacked.added.includes("Feb24_ICCP_WSDL-XSD/PurchaseControl.wsdl"));
    const strictIccp = await engine.loadEntry("Feb24_ICCP_WSDL-XSD/PurchaseControl.wsdl", {
      mode: "strict",
    });
    assert.equal(strictIccp.status, "ok");
    assert.ok(strictIccp.specText.includes('"maximum":9999999999999999'));
  }

  // 7. clearWorkspace wipes arena, files, and active entry
  await engine.clearWorkspace();
  const clearedState = engine.getState();
  assert.equal(clearedState.hasArena, false);
  assert.equal(clearedState.files.length, 0);
  assert.equal(clearedState.entryPath, "");

  // 8. persist: true on init saves uploads immediately and hydrates across reload
  const persistStore = new Map();
  const persistAdapter = {
    load: async () => Array.from(persistStore.entries()),
    save: async (k, b) => {
      persistStore.set(k, b);
    },
    remove: async (k) => {
      persistStore.delete(k);
    },
    clear: async () => {
      persistStore.clear();
    },
  };
  const engA = createInspectorEngine({
    wasmSource: fs.readFileSync(wasmPath),
    storage: persistAdapter,
    persist: true,
  });
  await engA.init();
  await engA.loadText("saved.json", precisionSpec, { mode: "strict" });
  assert.equal(persistStore.has("saved.json"), true);

  const engB = createInspectorEngine({
    wasmSource: fs.readFileSync(wasmPath),
    storage: persistAdapter,
    persist: true,
  });
  const reloaded = await engB.init();
  assert.equal(reloaded.restoredFiles, 1);
  assert.deepEqual(
    engB.getState().files.map((f) => f.path),
    ["saved.json"],
  );

  // 9. Explorer pagination handles >200 operations accurately
  const manyPaths = {};
  for (let i = 0; i < 235; i++) {
    manyPaths[`/item/${String(i).padStart(3, "0")}`] = {
      get: { operationId: `op_${i}`, responses: { 200: { description: "ok" } } },
    };
  }
  const bigRes = await engB.loadText(
    "many.json",
    JSON.stringify({
      openapi: "3.2.1",
      info: { title: "Many", version: "1" },
      paths: manyPaths,
    }),
    { mode: "strict" },
  );
  assert.equal(bigRes.status, "ok");
  const p1 = engB.queryExplorer({ group: "operations", offset: 0, limit: 200 });
  const p2 = engB.queryExplorer({ group: "operations", offset: 200, limit: 200 });
  assert.equal(p1.total, 235);
  assert.equal(p1.rows.length, 200);
  assert.equal(p2.rows.length, 35);

  // 10. exportSpec, active-base diff, empty-base diff guard, and OAS 3.2 additionalOperations
  const exported = engB.exportSpec();
  assert.equal(exported.filename, "many.openapi.json");
  assert.ok(exported.text.includes('"openapi":"3.2.1"'));

  const diffOut = await engB.diff(
    "",
    JSON.stringify({
      openapi: "3.2.1",
      info: { title: "Many", version: "2" },
      paths: {},
    }),
  );
  assert.equal(diffOut.has_breaking, true);

  const oas32Spec = JSON.stringify({
    openapi: "3.2.1",
    info: { title: "Oas32", version: "1.0.0" },
    servers: [{ url: "https://oas32.example.test" }],
    components: {
      securitySchemes: {
        oauth: {
          type: "oauth2",
          flows: {
            clientCredentials: {
              tokenUrl: "https://oas32.example.test/oauth/token",
              scopes: {},
            },
          },
        },
        cookieKey: { type: "apiKey", in: "cookie", name: "sid" },
      },
    },
    paths: {
      "/cache": {
        additionalOperations: {
          PURGE: {
            operationId: "purgeCache",
            security: [{ oauth: [] }, { cookieKey: [] }],
            parameters: [
              { name: "rawFilter", in: "querystring", schema: { type: "string" } },
              { name: "region", in: "cookie", schema: { type: "string" } },
            ],
            responses: { 200: { description: "purged" } },
          },
        },
      },
    },
  });
  const oas32Res = await engB.loadText("oas32.json", oas32Spec, { mode: "strict" });
  assert.equal(oas32Res.status, "ok");
  assert.equal(oas32Res.summary?.counts.operations, 1);
  const inspected32 = engB.inspect("operation", 0);
  assert.equal(inspected32.data.method, "purge");
  assert.equal(inspected32.data.securitySchemes.length, 2);

  // 11. Lazy inspectPointer for inline structs/arrays, response headers, and optional auth {}
  const nestedSpec = JSON.stringify({
    openapi: "3.2.1",
    info: { title: "Nested", version: "1" },
    components: {
      securitySchemes: { bearer: { type: "http", scheme: "bearer" } },
      schemas: {
        Tag: {
          type: "object",
          required: ["name"],
          properties: { name: { type: "string", description: "Tag label" } },
        },
      },
    },
    paths: {
      "/items": {
        get: {
          operationId: "listItems",
          security: [{}, { bearer: [] }],
          responses: {
            200: {
              description: "Items",
              headers: { Link: { description: "Pagination link", schema: { type: "string" } } },
              content: {
                "application/json": {
                  schema: {
                    type: "array",
                    items: {
                      type: "object",
                      properties: {
                        id: { type: "string", description: "Item ID" },
                        tag: { $ref: "#/components/schemas/Tag" },
                      },
                    },
                  },
                },
              },
            },
          },
        },
      },
    },
  });
  await engB.loadText("nested.json", nestedSpec, { mode: "strict" });
  const nestedOp = engB.inspect("operation", 0);
  assert.equal(nestedOp.data.securityRequired, false);
  assert.equal(nestedOp.data.responses[0].headers[0].name, "Link");
  assert.equal(nestedOp.data.responses[0].schema.arrayItem.summary.fields.length, 2);
  const tagField = nestedOp.data.responses[0].schema.arrayItem.summary.fields[1];
  assert.equal(tagField.expandPtr, "#/components/schemas/Tag");
  const expandedTag = engB.inspectPointer(tagField.expandPtr);
  assert.equal(expandedTag.fields[0].name, "name");
  assert.equal(expandedTag.fields[0].description, "Tag label");

  const optAuthEval = engB.evaluateComposer({ opIdx: 0, authValue: "" });
  assert.equal(optAuthEval.validation.authIssue, "");

  await engB.clearWorkspace();
  await assert.rejects(() => engB.diff("", oas32Spec), /No base specification loaded/);
  assert.throws(() => engB.exportSpec(), /No normalized spec loaded/);
});
