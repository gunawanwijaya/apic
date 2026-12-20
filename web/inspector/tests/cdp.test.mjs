import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import fs from "node:fs";
import http from "node:http";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../../..");
const bundleDir = path.join(repoRoot, ".cache/exert/bundle/inspector");
const wasmPath = path.join(repoRoot, ".cache/exert/bin/apic.wasm");

const MIME = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".wasm": "application/wasm",
  ".json": "application/json; charset=utf-8",
  ".svg": "image/svg+xml",
};

function findChrome() {
  const candidates = [
    process.env.CHROME_BIN,
    "/usr/bin/google-chrome",
    "/usr/bin/google-chrome-stable",
    "/usr/bin/chromium",
    "/usr/bin/chromium-browser",
    "/snap/bin/chromium",
  ].filter(Boolean);
  for (const bin of candidates) {
    if (bin && fs.existsSync(bin)) return bin;
  }
  const pathDirs = (process.env.PATH || "").split(path.delimiter);
  for (const name of ["google-chrome", "google-chrome-stable", "chromium", "chromium-browser"]) {
    for (const dir of pathDirs) {
      const full = path.join(dir, name);
      if (dir && fs.existsSync(full)) return full;
    }
  }
  return null;
}

function startStaticServer() {
  return new Promise((resolve, reject) => {
    const server = http.createServer((req, res) => {
      const rawUrl = (req.url || "/").split("?")[0];
      if (rawUrl === "/apic.wasm") {
        res.writeHead(200, { "Content-Type": "application/wasm" });
        fs.createReadStream(wasmPath).pipe(res);
        return;
      }
      const rel = rawUrl === "/" ? "index.html" : rawUrl.replace(/^\/+/, "");
      const target = path.resolve(bundleDir, rel);
      const inside = path.relative(bundleDir, target);
      if (inside.startsWith("..") || path.isAbsolute(inside) || !fs.existsSync(target)) {
        res.writeHead(404);
        res.end("not found");
        return;
      }
      const ext = path.extname(target);
      res.writeHead(200, { "Content-Type": MIME[ext] || "application/octet-stream" });
      fs.createReadStream(target).pipe(res);
    });
    server.on("error", reject);
    server.listen(0, "127.0.0.1", () => {
      const addr = server.address();
      if (!addr || typeof addr === "string") {
        reject(new Error("failed to bind local CDP static server"));
        return;
      }
      resolve({ server, url: `http://127.0.0.1:${addr.port}/` });
    });
  });
}

function launchChrome(chromeBin, userDataDir) {
  return new Promise((resolve, reject) => {
    const proc = spawn(
      chromeBin,
      [
        "--headless=new",
        "--no-sandbox",
        "--disable-setuid-sandbox",
        "--disable-dev-shm-usage",
        "--disable-gpu",
        "--disable-extensions",
        "--disable-background-networking",
        "--no-first-run",
        "--no-default-browser-check",
        "--remote-debugging-port=0",
        `--user-data-dir=${userDataDir}`,
        "about:blank",
      ],
      { stdio: ["ignore", "ignore", "pipe"] },
    );
    let stderrBuf = "";
    const timer = setTimeout(() => {
      proc.kill("SIGKILL");
      reject(new Error(`Timed out waiting for Chrome DevTools URL. stderr:\n${stderrBuf}`));
    }, 15000);

    proc.once("error", (err) => {
      clearTimeout(timer);
      reject(err);
    });
    proc.once("exit", (code) => {
      clearTimeout(timer);
      reject(new Error(`Chrome exited early with code ${code}. stderr:\n${stderrBuf}`));
    });
    proc.stderr.on("data", (chunk) => {
      stderrBuf += String(chunk);
      const m = stderrBuf.match(/DevTools listening on (ws:\/\/\S+)/);
      if (m) {
        clearTimeout(timer);
        resolve({ proc, wsUrl: m[1] });
      }
    });
  });
}

class CdpSession {
  constructor(ws) {
    this.ws = ws;
    this.seq = 0;
    this.pending = new Map();
    this.handlers = new Map();
    ws.addEventListener("message", (ev) => {
      const msg = JSON.parse(String(ev.data));
      if (msg.id !== undefined) {
        const waiter = this.pending.get(msg.id);
        if (!waiter) return;
        this.pending.delete(msg.id);
        if (msg.error) waiter.reject(new Error(`${msg.error.code}: ${msg.error.message}`));
        else waiter.resolve(msg.result);
        return;
      }
      if (msg.method) {
        const list = this.handlers.get(msg.method) || [];
        for (const fn of list) fn(msg.params, msg.sessionId);
      }
    });
  }

  on(method, fn) {
    const list = this.handlers.get(method) || [];
    list.push(fn);
    this.handlers.set(method, list);
  }

  send(method, params = {}, sessionId = undefined) {
    const id = ++this.seq;
    const payload = sessionId ? { id, method, params, sessionId } : { id, method, params };
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject });
      this.ws.send(JSON.stringify(payload));
    });
  }
}

async function waitForExpr(cdp, sessionId, expr, label, timeoutMs = 15000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const res = await cdp.send(
      "Runtime.evaluate",
      { expression: expr, returnByValue: true, awaitPromise: true },
      sessionId,
    );
    if (!res.exceptionDetails && res.result?.value) return res.result.value;
    await new Promise((r) => setTimeout(r, 100));
  }
  throw new Error(`Timed out waiting for: ${label}`);
}

async function evalValue(cdp, sessionId, expr) {
  const res = await cdp.send(
    "Runtime.evaluate",
    { expression: expr, returnByValue: true, awaitPromise: true },
    sessionId,
  );
  if (res.exceptionDetails) {
    throw new Error(`Page eval error: ${res.exceptionDetails.text}`);
  }
  return res.result?.value;
}

test("inspector headless CDP: 3-column sash, BigInt validation, DAG heal & mobile stack", async () => {
  assert.ok(
    fs.existsSync(path.join(bundleDir, "index.html")),
    "inspector bundle missing (run npm --prefix web run build)",
  );
  assert.ok(fs.existsSync(wasmPath), "apic.wasm missing (run make wasm-size)");
  const chromeBin = findChrome();
  assert.ok(chromeBin, "Chrome/Chromium binary not found (set CHROME_BIN)");

  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "apic-cdp-"));
  const xsdDir = path.join(tmpDir, "xsd");
  fs.mkdirSync(xsdDir, { recursive: true });
  const fragPath = path.join(xsdDir, "frag.xsd");
  const commonPath = path.join(xsdDir, "Common.xsd");
  fs.writeFileSync(
    fragPath,
    `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/v2" xmlns:cmn="http://ex.test/cmn">
  <xs:import namespace="http://ex.test/cmn" schemaLocation="Common.xsd"/>
  <xs:complexType name="Broken"><xs:sequence><xs:element name="m" type="cmn:Money"/></xs:sequence></xs:complexType>
  <xs:complexType name="Healthy"><xs:sequence><xs:element name="id" type="xs:string"/></xs:sequence></xs:complexType>
</xs:schema>`,
    "utf8",
  );
  fs.writeFileSync(
    commonPath,
    `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/cmn">
  <xs:simpleType name="Money"><xs:restriction base="xs:integer"><xs:maxInclusive value="9999999999999999"/></xs:restriction></xs:simpleType>
</xs:schema>`,
    "utf8",
  );

  const { server, url } = await startStaticServer();
  const userDataDir = path.join(tmpDir, "profile");
  const { proc, wsUrl } = await launchChrome(chromeBin, userDataDir);
  const ws = new WebSocket(wsUrl);
  await new Promise((resolve, reject) => {
    ws.addEventListener("open", resolve, { once: true });
    ws.addEventListener("error", reject, { once: true });
  });

  const cdp = new CdpSession(ws);
  const pageErrors = [];
  const consoleErrors = [];
  const httpFailures = [];

  try {
    const { targetId } = await cdp.send("Target.createTarget", { url: "about:blank" });
    const { sessionId } = await cdp.send("Target.attachToTarget", { targetId, flatten: true });

    cdp.on("Runtime.exceptionThrown", (params) => {
      pageErrors.push(
        params.exceptionDetails?.exception?.description ||
          params.exceptionDetails?.text ||
          "exception",
      );
    });
    cdp.on("Runtime.consoleAPICalled", (params) => {
      if (params.type === "error") {
        consoleErrors.push(params.args.map((a) => a.value ?? a.description ?? "").join(" "));
      }
    });
    cdp.on("Network.responseReceived", (params) => {
      if (params.response.status >= 400) {
        httpFailures.push(`${params.response.status} ${params.response.url}`);
      }
    });

    await cdp.send("Page.enable", {}, sessionId);
    await cdp.send("Runtime.enable", {}, sessionId);
    await cdp.send("Network.enable", {}, sessionId);
    await cdp.send("DOM.enable", {}, sessionId);
    await cdp.send(
      "Emulation.setDeviceMetricsOverride",
      { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false },
      sessionId,
    );

    await cdp.send("Page.navigate", { url }, sessionId);

    // 1. Wait for Worker + apic.wasm boot
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "STRICT" || document.querySelector(".top-status")?.textContent === "READY"`,
      "apic.wasm ready badge",
      20000,
    );
    assert.equal(
      await evalValue(cdp, sessionId, `document.querySelector(".top-status")?.textContent`),
      "READY",
    );

    // 2. Desktop 3-column hairline sash layout check
    const desktopGeo = await evalValue(
      cdp,
      sessionId,
      `(() => {
        const stage = document.querySelector('lay-ar[data-tiled="true"]');
        const panes = Array.from(stage?.querySelectorAll(":scope > section[data-pane]") || [])
          .map((el) => el.getBoundingClientRect())
          .sort((a, b) => a.left - b.left);
        const sashes = Array.from(stage?.querySelectorAll(':scope > div[data-lay-sash="x"]') || []).length;
        return {
          panes: panes.map((r) => ({ left: r.left, right: r.right, top: r.top, bottom: r.bottom, w: r.width })),
          sashes,
        };
      })()`,
    );
    assert.equal(desktopGeo.panes.length, 3);
    assert.equal(desktopGeo.sashes, 2);
    assert.ok(
      desktopGeo.panes[0].right <= desktopGeo.panes[1].left + 2,
      "explorer/contract overlap",
    );
    assert.ok(
      desktopGeo.panes[1].right <= desktopGeo.panes[2].left + 2,
      "contract/composer overlap",
    );

    // 3. Load built-in Demo Spec
    await evalValue(
      cdp,
      sessionId,
      `Array.from(document.querySelectorAll("button")).find((b) => b.textContent.includes("Load Demo Spec"))?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "STRICT" && Boolean(document.querySelector("textarea.editor-input"))`,
      "Demo spec loaded with composer textarea",
    );

    // 4. BigInt valid payload preserves 9999999999999999 across HTTP, cURL, and Fetch snippets
    await evalValue(
      cdp,
      sessionId,
      `(() => {
        const auth = document.querySelector('input[aria-label^="Auth credential"]');
        const idemp = document.querySelector('input[aria-label="header parameter Idempotency-Key"]');
        const ta = document.querySelector("textarea.editor-input");
        const setVal = (el, v) => {
          Object.getOwnPropertyDescriptor(Object.getPrototypeOf(el), "value").set.call(el, v);
          el.dispatchEvent(new Event("input", { bubbles: true }));
        };
        setVal(auth, "tok_sandbox");
        setVal(idemp, "0195f4c0-7e00-7000-8000-1a2b3c4d5e6f");
        setVal(ta, '{"merchant_ref":"INV-1","total":{"currency":"IDR","amount_minor":9999999999999999}}');
      })()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".ok-pill")?.textContent?.includes("Request matches contract")`,
      "BigInt valid request check",
    );
    for (const tab of ["http", "curl", "fetch"]) {
      await evalValue(cdp, sessionId, `document.querySelector('[data-wire="${tab}"]')?.click()`);
      await waitForExpr(
        cdp,
        sessionId,
        `document.querySelector(".wire-host")?.textContent?.includes("9999999999999999")`,
        `${tab} snippet preserves 9999999999999999`,
      );
    }

    // 5. BigInt overflow triggers wavy .sq-err underline + synced diagnostic card
    await evalValue(
      cdp,
      sessionId,
      `(() => {
        const ta = document.querySelector("textarea.editor-input");
        Object.getOwnPropertyDescriptor(Object.getPrototypeOf(ta), "value").set.call(
          ta,
          '{"merchant_ref":"INV-1","total":{"currency":"IDR","amount_minor":10000000000000000}}',
        );
        ta.dispatchEvent(new Event("input", { bubbles: true }));
      })()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector("textarea.editor-input")?.getAttribute("aria-invalid") === "true" &&
       Boolean(document.querySelector(".editor-backdrop .sq-err")) &&
       document.querySelector(".diag-card.is-err")?.textContent?.includes("<= 9999999999999999")`,
      "BigInt overflow diagnostic & wavy underline",
    );

    // 6. Single-line <input> UUID validation
    await evalValue(
      cdp,
      sessionId,
      `(() => {
        const idemp = document.querySelector('input[aria-label="header parameter Idempotency-Key"]');
        Object.getOwnPropertyDescriptor(Object.getPrototypeOf(idemp), "value").set.call(idemp, "not-a-uuid");
        idemp.dispatchEvent(new Event("input", { bubbles: true }));
      })()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `(() => {
        const idemp = document.querySelector('input[aria-label="header parameter Idempotency-Key"]');
        return idemp?.getAttribute("aria-invalid") === "true" &&
          idemp?.nextElementSibling?.textContent?.includes("Expected UUID");
      })()`,
      "Single-line input UUID validation",
    );

    // 7. Options drawer hygiene (no H/V split toggle, no layout JSON editor)
    await evalValue(
      cdp,
      sessionId,
      `Array.from(document.querySelectorAll("button")).find((b) => b.textContent.includes("Options"))?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `(() => { const d = document.querySelector(".options-drawer"); return Boolean(d && !d.hidden && getComputedStyle(d).display !== "none"); })()`,
      "Options drawer opens visually",
    );
    const optCheck = await evalValue(
      cdp,
      sessionId,
      `(() => {
        const d = document.querySelector(".options-drawer");
        return {
          textareas: d?.querySelectorAll("textarea").length || 0,
          hasSplit: /H Split|V Split/i.test(d?.textContent || ""),
          hasOpfs: /OPFS/i.test(d?.textContent || ""),
        };
      })()`,
    );
    assert.equal(optCheck.textareas, 0);
    assert.equal(optCheck.hasSplit, false);
    assert.equal(optCheck.hasOpfs, true);
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('button[aria-label="Close options"]')?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `(() => { const d = document.querySelector(".options-drawer"); return Boolean(d && d.hidden && getComputedStyle(d).display === "none"); })()`,
      "Options drawer hides visually",
    );

    // 8. Upload frag.xsd -> strict fail-closed DAG -> Skip & Partial -> upload Common.xsd -> healed STRICT
    const { root } = await cdp.send("DOM.getDocument", { depth: 1 }, sessionId);
    const { nodeId: fileNodeId } = await cdp.send(
      "DOM.querySelector",
      { nodeId: root.nodeId, selector: 'input[type="file"][accept*=".xsd"]' },
      sessionId,
    );
    await cdp.send("DOM.setFileInputFiles", { nodeId: fileNodeId, files: [fragPath] }, sessionId);

    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "MISSING · 1" &&
       Boolean(document.querySelector('[data-davis="chart graph"]'))`,
      "Strict fail-closed missing ref + davis/vis/graph DAG",
    );
    const dagSize = await evalValue(
      cdp,
      sessionId,
      `(() => {
        const g = document.querySelector('[data-davis="chart graph"]');
        const r = g?.getBoundingClientRect();
        return { w: r?.width || 0, h: r?.height || 0 };
      })()`,
    );
    assert.ok(
      dagSize.w > 100 && dagSize.h > 100,
      `DAG canvas collapsed: ${JSON.stringify(dagSize)}`,
    );

    await evalValue(
      cdp,
      sessionId,
      `Array.from(document.querySelectorAll("button")).find((b) => b.textContent.includes("Skip & Partial"))?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "PARTIAL · 1"`,
      "Skip & Partial badge",
    );

    const { root: root2 } = await cdp.send("DOM.getDocument", { depth: 1 }, sessionId);
    const { nodeId: fileNodeId2 } = await cdp.send(
      "DOM.querySelector",
      { nodeId: root2.nodeId, selector: 'input[type="file"][accept*=".xsd"]' },
      sessionId,
    );
    await cdp.send(
      "DOM.setFileInputFiles",
      { nodeId: fileNodeId2, files: [commonPath] },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "STRICT"`,
      "Healed back to STRICT after uploading Common.xsd",
    );

    // 9. Mobile vertical stack check (390x844)
    await cdp.send(
      "Emulation.setDeviceMetricsOverride",
      { width: 390, height: 844, deviceScaleFactor: 2, mobile: true },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `(() => {
        const stage = document.querySelector('lay-ar[data-tiled="true"]');
        const sashes = Array.from(stage?.querySelectorAll(':scope > div[data-lay-sash]') || []);
        return sashes.every((s) => getComputedStyle(s).display === "none");
      })()`,
      "Mobile hides hairline sashes",
    );
    const mobileGeo = await evalValue(
      cdp,
      sessionId,
      `(() => {
        const stage = document.querySelector('lay-ar[data-tiled="true"]');
        const panes = Array.from(stage?.querySelectorAll(":scope > section[data-pane]") || [])
          .map((el) => el.getBoundingClientRect());
        const overflowers = Array.from(document.querySelectorAll("*"))
          .map((el) => {
            const r = el.getBoundingClientRect();
            return {
              tag: el.tagName.toLowerCase(),
              cls: typeof el.className === "string" ? el.className.trim().slice(0, 48) : "",
              left: Math.round(r.left * 10) / 10,
              right: Math.round(r.right * 10) / 10,
              w: Math.round(r.width * 10) / 10,
              pos: getComputedStyle(el).position,
            };
          })
          .filter((x) => x.right > 390.5 && x.pos !== "fixed")
          .slice(0, 12);
        return {
          panes: panes.map((r) => ({ top: r.top, bottom: r.bottom, left: r.left, w: r.width })),
          clientWidth: document.documentElement.clientWidth,
          scrollWidth: document.documentElement.scrollWidth,
          overflowers,
        };
      })()`,
    );
    assert.equal(mobileGeo.panes.length, 3);
    assert.ok(
      mobileGeo.panes[1].top >= mobileGeo.panes[0].bottom - 2,
      "mobile pane 0/1 not stacked",
    );
    assert.ok(
      mobileGeo.panes[2].top >= mobileGeo.panes[1].bottom - 2,
      "mobile pane 1/2 not stacked",
    );
    assert.ok(
      mobileGeo.scrollWidth <= 391,
      `mobile horizontal overflow: scroll=${mobileGeo.scrollWidth} client=${mobileGeo.clientWidth} offenders=${JSON.stringify(mobileGeo.overflowers)}`,
    );

    assert.deepEqual(pageErrors, [], `Unhandled page errors: ${pageErrors.join(" | ")}`);
    assert.deepEqual(consoleErrors, [], `Console errors: ${consoleErrors.join(" | ")}`);
    assert.deepEqual(httpFailures, [], `HTTP failures: ${httpFailures.join(" | ")}`);
  } finally {
    try {
      ws.close();
    } catch {
      // Ignore close race.
    }
    proc.kill("SIGKILL");
    server.close();
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
});
