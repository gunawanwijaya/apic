import fs from "node:fs";
import http from "node:http";
import path from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const MIME = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".wasm": "application/wasm",
  ".json": "application/json; charset=utf-8",
  ".svg": "image/svg+xml",
};

/** @param {string | undefined} raw */
function normalizeBasePath(raw) {
  const s = String(raw || "").trim();
  if (!s || s === "/") return "";
  const withLead = s.startsWith("/") ? s : `/${s}`;
  return withLead.replace(/\/+$/, "");
}

/**
 * Start a no-store local HTTP server for the built Inspector bundle + apic.wasm.
 * Supports optional subpath mounting (e.g. basePath: "/inspector") matching GitHub Pages.
 * @param {{
 *   bundleDir?: string,
 *   wasmPath?: string,
 *   basePath?: string,
 *   host?: string,
 *   port?: number,
 *   logRequests?: boolean,
 * }} [opts]
 * @returns {Promise<{ server: http.Server, url: string, port: number }>}
 */
export function startInspectorServer(opts = {}) {
  const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../..");
  const bundleDir = path.resolve(
    opts.bundleDir || path.join(repoRoot, ".cache/exert/bundle/inspector"),
  );
  const wasmPath = path.resolve(opts.wasmPath || path.join(repoRoot, ".cache/exert/bin/apic.wasm"));
  const basePath = normalizeBasePath(opts.basePath);
  const host = opts.host || "127.0.0.1";
  const port = opts.port ?? 0;
  const logRequests = Boolean(opts.logRequests);

  return new Promise((resolve, reject) => {
    const server = http.createServer((req, res) => {
      const rawUrl = (req.url || "/").split("?")[0];
      const log = (status, note = "") => {
        if (logRequests)
          console.log(`${status} ${req.method} ${req.url}${note ? ` (${note})` : ""}`);
      };

      if (basePath) {
        if (rawUrl === basePath) {
          res.writeHead(301, { Location: `${basePath}/`, "Cache-Control": "no-store" });
          res.end();
          log(301, "redirect");
          return;
        }
        if (!rawUrl.startsWith(`${basePath}/`)) {
          res.writeHead(404, {
            "Content-Type": "text/plain; charset=utf-8",
            "Cache-Control": "no-store",
          });
          res.end(`Not found (mounted at ${basePath}/)`);
          log(404, "outside-base");
          return;
        }
      }

      const subUrl = basePath ? rawUrl.slice(basePath.length) : rawUrl;
      const defaultDoc = fs.existsSync(path.join(bundleDir, "inspector.min.html"))
        ? "inspector.min.html"
        : "index.html";
      const rel = subUrl === "/" ? defaultDoc : subUrl.replace(/^\/+/, "");
      const target = path.resolve(bundleDir, rel);
      const inside = path.relative(bundleDir, target);

      if (
        !inside.startsWith("..") &&
        !path.isAbsolute(inside) &&
        fs.existsSync(target) &&
        !fs.statSync(target).isDirectory()
      ) {
        const ext = path.extname(target);
        const ct = MIME[ext] || "application/octet-stream";
        res.writeHead(200, { "Content-Type": ct, "Cache-Control": "no-store" });
        fs.createReadStream(target).pipe(res);
        log(200, ct);
        return;
      }

      if (rel === "apic.wasm") {
        if (!fs.existsSync(wasmPath)) {
          res.writeHead(404, { "Cache-Control": "no-store" });
          res.end("apic.wasm missing");
          log(404, "wasm-missing");
          return;
        }
        res.writeHead(200, {
          "Content-Type": "application/wasm",
          "Cache-Control": "no-store",
        });
        fs.createReadStream(wasmPath).pipe(res);
        log(200, "application/wasm");
        return;
      }

      res.writeHead(404, { "Cache-Control": "no-store" });
      res.end("not found");
      log(404, "missing");
    });

    server.on("error", reject);
    server.listen(port, host, () => {
      const addr = server.address();
      if (!addr || typeof addr === "string") {
        reject(new Error("failed to bind inspector server"));
        return;
      }
      resolve({
        server,
        port: addr.port,
        url: `http://${host}:${addr.port}${basePath}/`,
      });
    });
  });
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  let host = "127.0.0.1";
  let port = 8080;
  let bundleDir;
  let wasmPath;
  let basePath = "/";
  for (let i = 2; i < process.argv.length; i++) {
    if (process.argv[i] === "--port" && process.argv[i + 1]) {
      port = Number.parseInt(process.argv[++i], 10);
    } else if (process.argv[i] === "--host" && process.argv[i + 1]) {
      host = process.argv[++i];
    } else if (process.argv[i] === "--dir" && process.argv[i + 1]) {
      bundleDir = process.argv[++i];
    } else if (process.argv[i] === "--wasm" && process.argv[i + 1]) {
      wasmPath = process.argv[++i];
    } else if (process.argv[i] === "--base" && process.argv[i + 1]) {
      basePath = process.argv[++i];
    }
  }
  const { url } = await startInspectorServer({
    host,
    port,
    bundleDir,
    wasmPath,
    basePath,
    logRequests: true,
  });
  console.log(`Serving apic Inspector at ${url}`);
}
