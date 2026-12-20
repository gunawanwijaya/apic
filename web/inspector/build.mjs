import crypto from "node:crypto";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import * as esbuild from "esbuild";

const inspectorDir = path.dirname(fileURLToPath(import.meta.url));
const webDir = path.resolve(inspectorDir, "..");
const repoRoot = path.resolve(webDir, "..");
const outDir = path.join(repoRoot, ".cache/exert/bundle/inspector");
const SHELL_BUDGET_BYTES = 262144;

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
const digest = crypto
  .createHash("sha256")
  .update(jsBytes)
  .update(wkBytes)
  .update(cssBytes)
  .digest("hex")
  .slice(0, 8);

const htmlSrc = fs.readFileSync(path.join(inspectorDir, "index.html"), "utf8");
const htmlOut = htmlSrc
  .replace("./inspector.min.css", `./inspector.min.css?v=${digest}`)
  .replace("./inspector.min.js", `./inspector.min.js?v=${digest}`);
const htmlPath = path.join(outDir, "index.html");
fs.writeFileSync(htmlPath, htmlOut, "utf8");

const totalBytes =
  Buffer.byteLength(htmlOut, "utf8") +
  jsBytes.byteLength +
  wkBytes.byteLength +
  cssBytes.byteLength;

console.log(
  `[inspector build] hash=${digest} html=${Buffer.byteLength(htmlOut)}B js=${jsBytes.byteLength}B worker=${wkBytes.byteLength}B css=${cssBytes.byteLength}B total=${totalBytes}B/${SHELL_BUDGET_BYTES}B`,
);
if (totalBytes > SHELL_BUDGET_BYTES) {
  console.error(`ERROR: shell bundle exceeded ${SHELL_BUDGET_BYTES}B budget`);
  process.exit(1);
}
