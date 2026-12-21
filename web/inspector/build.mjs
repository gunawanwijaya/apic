import crypto from "node:crypto";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import * as esbuild from "esbuild";

const inspectorDir = path.dirname(fileURLToPath(import.meta.url));
const webDir = path.resolve(inspectorDir, "..");
const repoRoot = path.resolve(webDir, "..");

/**
 * Fallback to .exert.jsonl budget_web_shell_bytes when invoked outside exert.
 * @param {string} root
 * @returns {number}
 */
function readBudgetFromExert(root) {
  const exertPath = path.join(root, ".exert.jsonl");
  if (!fs.existsSync(exertPath)) return 0;
  for (const line of fs.readFileSync(exertPath, "utf8").split("\n")) {
    const trimmed = line.trim();
    if (!trimmed) continue;
    const row = JSON.parse(trimmed);
    if (row.kind === "fact" && row.id === "budget_web_shell_bytes") {
      const n = Number(row.default);
      if (Number.isInteger(n) && n > 0) return n;
    }
  }
  return 0;
}

let outDir = path.join(repoRoot, ".cache/exert/bundle/inspector");
let withWasm = "";
let shellBudgetBytes = 0;
for (let i = 2; i < process.argv.length; i++) {
  if (process.argv[i] === "--out" && process.argv[i + 1]) {
    outDir = path.resolve(process.argv[++i]);
  } else if (process.argv[i] === "--with-wasm" && process.argv[i + 1]) {
    withWasm = path.resolve(process.argv[++i]);
  } else if (process.argv[i] === "--budget" && process.argv[i + 1]) {
    shellBudgetBytes = Number.parseInt(process.argv[++i], 10);
  }
}
if (!Number.isInteger(shellBudgetBytes) || shellBudgetBytes <= 0) {
  shellBudgetBytes = readBudgetFromExert(repoRoot);
}
if (!Number.isInteger(shellBudgetBytes) || shellBudgetBytes <= 0) {
  console.error(
    "ERROR: missing shell budget (--budget <bytes> or .exert.jsonl budget_web_shell_bytes)",
  );
  process.exit(1);
}

/** @param {Buffer} buf */
function shortHash(buf) {
  return crypto.createHash("sha256").update(buf).digest("hex").slice(0, 8);
}

fs.rmSync(outDir, { recursive: true, force: true });
fs.mkdirSync(outDir, { recursive: true });

await esbuild.build({
  absWorkingDir: webDir,
  entryPoints: {
    "inspector.min": "inspector/src/ui/main.js",
    "worker.min": "inspector/src/worker.js",
  },
  outdir: outDir,
  bundle: true,
  format: "esm",
  target: "es2022",
  minify: true,
  legalComments: "none",
});

const cssRes = await esbuild.build({
  absWorkingDir: webDir,
  entryPoints: ["inspector/src/ui/styles.css"],
  outfile: path.join(outDir, "inspector.min.css"),
  bundle: true,
  minify: true,
  legalComments: "none",
});
if (cssRes.errors.length > 0) {
  process.exit(1);
}

const jsBytes = fs.readFileSync(path.join(outDir, "inspector.min.js"));
const wkBytes = fs.readFileSync(path.join(outDir, "worker.min.js"));
const cssBytes = fs.readFileSync(path.join(outDir, "inspector.min.css"));
const jsHash = shortHash(jsBytes);
const wkHash = shortHash(wkBytes);
const cssHash = shortHash(cssBytes);
const shellHash = crypto
  .createHash("sha256")
  .update(jsBytes)
  .update(wkBytes)
  .update(cssBytes)
  .digest("hex")
  .slice(0, 8);

let wasmHash = shellHash;
let wasmLen = 0;
if (withWasm) {
  if (!fs.existsSync(withWasm)) {
    console.error(`ERROR: --with-wasm file not found: ${withWasm}`);
    process.exit(1);
  }
  const wasmBytes = fs.readFileSync(withWasm);
  wasmHash = shortHash(wasmBytes);
  wasmLen = wasmBytes.byteLength;
  fs.writeFileSync(path.join(outDir, "apic.wasm"), wasmBytes);
}

const htmlSrc = fs.readFileSync(path.join(inspectorDir, "index.html"), "utf8");
const htmlOut = htmlSrc
  .replace("./inspector.min.css", `./inspector.min.css?v=${cssHash}`)
  .replace("./inspector.min.js", `./inspector.min.js?v=${jsHash}`)
  .replace(
    '<div id="app"></div>',
    `<div id="app" data-worker-url="./worker.min.js?v=${wkHash}" data-wasm-url="./apic.wasm?v=${wasmHash}"></div>`,
  );
const htmlPath = path.join(outDir, "index.html");
fs.writeFileSync(htmlPath, htmlOut, "utf8");

const totalBytes =
  Buffer.byteLength(htmlOut, "utf8") +
  jsBytes.byteLength +
  wkBytes.byteLength +
  cssBytes.byteLength;

console.log(
  `[inspector build] out=${path.relative(repoRoot, outDir) || "."} hash=${shellHash} html=${Buffer.byteLength(htmlOut)}B js=${jsBytes.byteLength}B worker=${wkBytes.byteLength}B css=${cssBytes.byteLength}B shell=${totalBytes}B/${shellBudgetBytes}B${wasmLen ? ` wasm=${wasmLen}B(${wasmHash})` : ""}`,
);
if (totalBytes > shellBudgetBytes) {
  console.error(`ERROR: shell bundle exceeded ${shellBudgetBytes}B budget`);
  process.exit(1);
}
