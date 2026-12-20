import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

import { createApic, parseJSONPreservingBigInts } from "../src/apic.js";
import {
  composeResolvers,
  createFetchResolver,
  createFileMapResolver,
  normalizeRelativeRef,
} from "../src/resolvers.js";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../..");

test("parseJSONPreservingBigInts preserves >53-bit ICCP CurrencyType values", () => {
  const raw = '{"max":9999999999999999,"edge":9007199254740993,"neg":-9007199254740993,"small":42}';
  const parsed = parseJSONPreservingBigInts(raw);
  const roundTripped = JSON.stringify(parsed);
  assert.equal(roundTripped, raw);
});

test("resolvers enforce containment, fallback order, and fail-closed HTTP", async () => {
  assert.equal(normalizeRelativeRef("./a/../b.xsd"), "b.xsd");
  assert.throws(() => normalizeRelativeRef("../escape.xsd"));
  assert.throws(() => normalizeRelativeRef("/abs.xsd"));

  const local = createFileMapResolver(new Map([["sub/defs.yaml", "type: string\n"]]), {
    base: "sub",
  });
  assert.equal(await local("./defs.yaml"), "type: string\n");
  await assert.rejects(() => local("missing.yaml"));

  const deniedHttp = createFetchResolver({ allowHttp: false });
  await assert.rejects(() => deniedHttp("https://example.test/a.xsd"), /denied/);

  const okHttp = createFetchResolver({
    allowHttp: true,
    fetchFn: async () => new Response("type: integer\n", { status: 200 }),
  });
  const composed = composeResolvers(local, okHttp);
  assert.equal(await composed("https://example.test/a.xsd"), "type: integer\n");
});

test("apic.wasm strict vs partial mode and precision parity", async (t) => {
  const wasmPath = path.join(repoRoot, ".cache/exert/bin/apic.wasm");
  if (!fs.existsSync(wasmPath)) {
    if (process.env.CI) assert.fail("apic.wasm missing in CI");
    t.skip("apic.wasm not built yet");
    return;
  }
  const apic = await createApic(fs.readFileSync(wasmPath));

  const frag = `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/v2" xmlns:cmn="http://ex.test/cmn">
  <xs:import namespace="http://ex.test/cmn" schemaLocation="Common.xsd"/>
  <xs:complexType name="Broken"><xs:sequence><xs:element name="x" type="cmn:Money"/></xs:sequence></xs:complexType>
  <xs:complexType name="Healthy"><xs:sequence><xs:element name="id" type="xs:string"/></xs:sequence></xs:complexType>
</xs:schema>`;

  const missingResolver = async () => {
    throw new Error("missing");
  };
  await assert.rejects(() => apic.normalize(frag, { partial: false, resolve: missingResolver }));

  const partial = await apic.normalize(frag, { partial: true, resolve: missingResolver });
  assert.equal(partial.partial, true);
  assert.deepEqual(partial.graph.missing, ["Common.xsd"]);
  assert.ok(partial.spec.components.schemas.Healthy);
  assert.equal(partial.spec.components.schemas.Broken, undefined);

  const iccpSep26 = path.join(
    repoRoot,
    ".cache/corpus/ICCP_WSDL_XSD/September26_ICCP_XSD/PurchaseControl2-2026.xsd",
  );
  if (fs.existsSync(iccpSep26)) {
    const sepRes = await apic.normalize(fs.readFileSync(iccpSep26, "utf8"), {
      partial: true,
      resolve: missingResolver,
    });
    assert.equal(sepRes.partial, true);
    assert.ok(sepRes.graph.nodes.length > 0);
  }
});

test("web/src zero-build ESM SDK has zero lmnop dependencies", () => {
  const sdkDir = path.join(repoRoot, "web/src");
  for (const name of fs.readdirSync(sdkDir)) {
    if (!name.endsWith(".js")) continue;
    const text = fs.readFileSync(path.join(sdkDir, name), "utf8");
    assert.doesNotMatch(text, /from\s+["']lmnop/, `${name} must not import lmnop`);
  }
});
