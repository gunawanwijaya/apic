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

/** @param {Buffer | Uint8Array} buf */
function shortHash(buf) {
  return crypto.createHash("sha256").update(buf).digest("hex").slice(0, 8);
}

fs.rmSync(outDir, { recursive: true, force: true });
fs.mkdirSync(outDir, { recursive: true });

const jsRes = await esbuild.build({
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
  write: false,
});

const cssRes = await esbuild.build({
  absWorkingDir: webDir,
  entryPoints: ["inspector/src/ui/styles.css"],
  outfile: path.join(outDir, "inspector.min.css"),
  bundle: true,
  minify: true,
  legalComments: "none",
  write: false,
});
if (jsRes.errors.length > 0 || cssRes.errors.length > 0) {
  process.exit(1);
}

const uiFile = jsRes.outputFiles.find((f) => f.path.endsWith("inspector.min.js"));
const wkFile = jsRes.outputFiles.find((f) => f.path.endsWith("worker.min.js"));
const cssFile = cssRes.outputFiles[0];
if (!uiFile || !wkFile || !cssFile) {
  console.error("ERROR: esbuild did not return expected in-memory artifacts");
  process.exit(1);
}

const shellHash = crypto
  .createHash("sha256")
  .update(uiFile.contents)
  .update(wkFile.contents)
  .update(cssFile.contents)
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

const safeCss = cssFile.text.replace(/<\/(style)/gi, "\\3c /$1 ");
const safeWorkerJson = JSON.stringify(wkFile.text).replace(/<(?=\/?script|!--)/gi, "\\u003c");
const safeUiJs = uiFile.text.replace(/<\/(script)/gi, "<\\/$1").replace(/<!--/g, "\\x3c!--");
const bootstrapJs = `{const a=document.getElementById("app");if(a){a.dataset.workerUrl=URL.createObjectURL(new Blob([${safeWorkerJson}],{type:"text/javascript"}));a.dataset.wasmUrl=new URL(a.dataset.wasmUrl||"./apic.wasm",document.baseURI).href;}}\n`;
const inlineJs = bootstrapJs + safeUiJs;
const scriptSha256 = crypto.createHash("sha256").update(inlineJs, "utf8").digest("base64");

const htmlSrc = fs.readFileSync(path.join(inspectorDir, "index.html"), "utf8");
const cspNeedle = "script-src 'self' 'wasm-unsafe-eval'; worker-src 'self';";
const cssNeedle = '<link rel="stylesheet" href="./inspector.min.css" />';
const appNeedle = '<div id="app"></div>';
const jsNeedle = '<script type="module" src="./inspector.min.js"></script>';
for (const needle of [cspNeedle, cssNeedle, appNeedle, jsNeedle]) {
  if (!htmlSrc.includes(needle)) {
    console.error(`ERROR: index.html template missing expected anchor: ${needle}`);
    process.exit(1);
  }
}

const htmlOut = htmlSrc
  .replace(
    cspNeedle,
    () => `script-src 'sha256-${scriptSha256}' 'wasm-unsafe-eval'; worker-src 'self' blob:;`,
  )
  .replace(cssNeedle, () => `<style>${safeCss}</style>`)
  .replace(appNeedle, () => `<div id="app" data-wasm-url="./apic.wasm?v=${wasmHash}"></div>`)
  .replace(jsNeedle, () => `<script type="module">${inlineJs}</script>`);

const outHtmlPath = path.join(outDir, "inspector.min.html");
fs.writeFileSync(outHtmlPath, htmlOut, "utf8");

const totalBytes = Buffer.byteLength(htmlOut, "utf8");
console.log(
  `[inspector build] out=${path.relative(repoRoot, outHtmlPath)} hash=${shellHash} js=${uiFile.contents.byteLength}B worker=${wkFile.contents.byteLength}B css=${cssFile.contents.byteLength}B html=${totalBytes}B/${shellBudgetBytes}B${wasmLen ? ` wasm=${wasmLen}B(${wasmHash})` : ""}`,
);
if (totalBytes > shellBudgetBytes) {
  console.error(`ERROR: inspector.min.html exceeded ${shellBudgetBytes}B budget`);
  process.exit(1);
}
