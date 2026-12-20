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

/**
 * Start a no-store local HTTP server for the built Inspector bundle + apic.wasm.
 * @param {{
 *   bundleDir?: string,
 *   wasmPath?: string,
 *   host?: string,
 *   port?: number,
 * }} [opts]
 * @returns {Promise<{ server: http.Server, url: string, port: number }>}
 */
export function startInspectorServer(opts = {}) {
  const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../..");
  const bundleDir = path.resolve(
    opts.bundleDir || path.join(repoRoot, ".cache/exert/bundle/inspector"),
  );
  const wasmPath = path.resolve(opts.wasmPath || path.join(repoRoot, ".cache/exert/bin/apic.wasm"));
  const host = opts.host || "127.0.0.1";
  const port = opts.port ?? 0;

  return new Promise((resolve, reject) => {
    const server = http.createServer((req, res) => {
      const rawUrl = (req.url || "/").split("?")[0];
      if (rawUrl === "/apic.wasm") {
        if (!fs.existsSync(wasmPath)) {
          res.writeHead(404, { "Cache-Control": "no-store" });
          res.end("apic.wasm missing");
          return;
        }
        res.writeHead(200, {
          "Content-Type": "application/wasm",
          "Cache-Control": "no-store",
        });
        fs.createReadStream(wasmPath).pipe(res);
        return;
      }

      const rel = rawUrl === "/" ? "index.html" : rawUrl.replace(/^\/+/, "");
      const target = path.resolve(bundleDir, rel);
      const inside = path.relative(bundleDir, target);
      if (inside.startsWith("..") || path.isAbsolute(inside) || !fs.existsSync(target)) {
        res.writeHead(404, { "Cache-Control": "no-store" });
        res.end("not found");
        return;
      }
      const ext = path.extname(target);
      res.writeHead(200, {
        "Content-Type": MIME[ext] || "application/octet-stream",
        "Cache-Control": "no-store",
      });
      fs.createReadStream(target).pipe(res);
    });

    server.on("error", reject);
    server.listen(port, host, () => {
      const addr = server.address();
      if (!addr || typeof addr === "string") {
        reject(new Error("failed to bind inspector server"));
        return;
      }
      resolve({ server, port: addr.port, url: `http://${host}:${addr.port}/` });
    });
  });
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  let host = "127.0.0.1";
  let port = 8080;
  for (let i = 2; i < process.argv.length; i++) {
    if (process.argv[i] === "--port" && process.argv[i + 1]) {
      port = Number.parseInt(process.argv[++i], 10);
    } else if (process.argv[i] === "--host" && process.argv[i + 1]) {
      host = process.argv[++i];
    }
  }
  const { url } = await startInspectorServer({ host, port });
  console.log(`Serving apic Inspector at ${url}`);
}
