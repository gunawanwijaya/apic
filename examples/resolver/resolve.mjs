import fs from "node:fs";
import path from "node:path";
import { createApic } from "../../web/src/apic.js";
import { composeResolvers, createFetchResolver } from "../../web/src/resolvers.js";

const specPath = process.argv[2];
if (!specPath) {
  console.error("usage: node examples/resolver/resolve.mjs <spec-path>");
  process.exit(2);
}

const wasmPath = path.resolve(process.env.APIC_WASM_PATH ?? ".cache/exert/bin/apic.wasm");
const rootDir = fs.realpathSync(path.resolve(process.env.RESOLVER_ROOT ?? "."));
const baseSub = process.env.RESOLVER_BASE ?? ".";
const allowHttp = process.env.RESOLVER_ALLOW_HTTP === "1";

const headers = {};
if (process.env.BEARER_TOKEN) headers.Authorization = `Bearer ${process.env.BEARER_TOKEN}`;
else if (process.env.BASIC_AUTH) headers.Authorization = `Basic ${Buffer.from(process.env.BASIC_AUTH).toString("base64")}`;

const localResolver = (target) => {
  const raw = String(target || "").trim();
  if (!raw || path.isAbsolute(raw) || /^[a-zA-Z][a-zA-Z0-9+.-]*:\/\//.test(raw)) {
    throw new Error(`ref "${target}" is not a relative local path`);
  }
  const candidates = baseSub && baseSub !== "."
    ? [path.resolve(rootDir, baseSub, raw), path.resolve(rootDir, raw)]
    : [path.resolve(rootDir, raw)];
  for (const cand of candidates) {
    if (!fs.existsSync(cand)) continue;
    const real = fs.realpathSync(cand);
    const rel = path.relative(rootDir, real);
    if (!rel || rel.startsWith("..") || path.isAbsolute(rel)) {
      throw new Error(`ref "${target}" escapes RESOLVER_ROOT`);
    }
    if (!fs.statSync(real).isFile()) continue;
    return fs.readFileSync(real, "utf8");
  }
  throw new Error(`missing local ref "${target}"`);
};

const remoteResolver = createFetchResolver({ allowHttp, headers });
const resolve = composeResolvers(localResolver, remoteResolver);

const apic = await createApic(fs.readFileSync(wasmPath));
const res = await apic.normalize(fs.readFileSync(specPath, "utf8"), { resolve });
process.stdout.write(`${res.specText}\n`);
