import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { after, before, describe, it } from "node:test";
import { fileURLToPath } from "node:url";

import { startInspectorServer } from "../serve.mjs";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../../..");
const bundleDir = path.join(repoRoot, ".cache/exert/bundle/inspector");
const wasmPath = path.join(repoRoot, ".cache/exert/bin/apic.wasm");
const shotsDir = path.join(repoRoot, ".cache/exert/screenshots");
const saveShots = process.env.SAVE_SHOTS === "1";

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
    await new Promise((r) => setTimeout(r, 80));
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

async function setFileInput(cdp, sessionId, files) {
  const { root } = await cdp.send("DOM.getDocument", { depth: 1 }, sessionId);
  const { nodeId } = await cdp.send(
    "DOM.querySelector",
    { nodeId: root.nodeId, selector: 'input[type="file"][accept*=".xsd"]' },
    sessionId,
  );
  await cdp.send("DOM.setFileInputFiles", { nodeId, files }, sessionId);
}

async function captureShot(cdp, sessionId, name, beyond = false) {
  if (!saveShots) return;
  fs.mkdirSync(shotsDir, { recursive: true });
  await new Promise((r) => setTimeout(r, 180));
  const { data } = await cdp.send(
    "Page.captureScreenshot",
    { format: "png", captureBeyondViewport: beyond },
    sessionId,
  );
  fs.writeFileSync(path.join(shotsDir, name), Buffer.from(data, "base64"));
}

async function callOnDocument(cdp, sessionId, functionDeclaration, args) {
  const docObj = await cdp.send(
    "Runtime.evaluate",
    { expression: "document", returnByValue: false },
    sessionId,
  );
  const objectId = docObj.result?.objectId;
  if (docObj.exceptionDetails || !objectId) {
    throw new Error(
      `Failed to acquire document handle: ${docObj.exceptionDetails?.text || "no objectId"}`,
    );
  }
  try {
    const res = await cdp.send(
      "Runtime.callFunctionOn",
      {
        objectId,
        functionDeclaration,
        arguments: args.map((value) => ({ value })),
        returnByValue: true,
        awaitPromise: true,
      },
      sessionId,
    );
    if (res.exceptionDetails) {
      throw new Error(`Page call error: ${res.exceptionDetails.text}`);
    }
    return res.result?.value;
  } finally {
    cdp.send("Runtime.releaseObject", { objectId }, sessionId).catch(() => {});
  }
}

async function clickButtonContaining(cdp, sessionId, needle) {
  await callOnDocument(
    cdp,
    sessionId,
    `function (needle) {
      Array.from(this.querySelectorAll("button"))
        .find((b) => b.textContent?.includes(needle))
        ?.click();
    }`,
    [needle],
  );
}

async function setControlValue(cdp, sessionId, selector, value) {
  await callOnDocument(
    cdp,
    sessionId,
    `function (selector, value) {
      const el = this.querySelector(selector);
      if (!el) throw new Error("missing selector: " + selector);
      Object.getOwnPropertyDescriptor(Object.getPrototypeOf(el), "value").set.call(el, value);
      el.dispatchEvent(new Event("input", { bubbles: true }));
    }`,
    [selector, value],
  );
}

describe("apic Inspector behavioral & visual-regression CDP suite", () => {
  let tmpDir;
  let server;
  let proc;
  let ws;
  let cdp;
  let sessionId;
  let fragPath;
  let commonPath;
  let altCommonPath;
  let badZipPath;
  let apiKeySpecPath;
  let xmlSpecPath;
  let oas32SpecPath;
  let manyOpsSpecPath;

  const pageErrors = [];
  const consoleErrors = [];
  const httpFailures = [];

  before(async () => {
    assert.ok(
      fs.existsSync(path.join(bundleDir, "inspector.min.html")),
      "inspector bundle missing (run npm --prefix web run build)",
    );
    assert.ok(fs.existsSync(wasmPath), "apic.wasm missing (run make wasm-size)");
    for (const sidecar of [
      "index.html",
      "inspector.min.js",
      "worker.min.js",
      "inspector.min.css",
    ]) {
      assert.ok(
        !fs.existsSync(path.join(bundleDir, sidecar)),
        `unexpected non-inlined sidecar in bundleDir: ${sidecar}`,
      );
    }
    const chromeBin = findChrome();
    assert.ok(chromeBin, "Chrome/Chromium binary not found (set CHROME_BIN)");

    tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "apic-cdp-"));
    const xsdDir = path.join(tmpDir, "xsd");
    const altDir = path.join(tmpDir, "alt");
    fs.mkdirSync(xsdDir, { recursive: true });
    fs.mkdirSync(altDir, { recursive: true });

    fragPath = path.join(xsdDir, "frag.xsd");
    commonPath = path.join(xsdDir, "Common.xsd");
    altCommonPath = path.join(altDir, "Common.xsd");
    badZipPath = path.join(tmpDir, "corrupt.zip");
    apiKeySpecPath = path.join(tmpDir, "apikey.json");
    xmlSpecPath = path.join(tmpDir, "soap.json");
    oas32SpecPath = path.join(tmpDir, "oas32.json");
    manyOpsSpecPath = path.join(tmpDir, "many-ops.json");

    fs.writeFileSync(
      fragPath,
      `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/v2" xmlns:cmn="http://ex.test/cmn">
  <xs:import namespace="http://ex.test/cmn" schemaLocation="Common.xsd"/>
  <xs:complexType name="Broken"><xs:sequence><xs:element name="m" type="cmn:Money"/></xs:sequence></xs:complexType>
  <xs:complexType name="Healthy"><xs:sequence><xs:element name="id" type="xs:string"/></xs:sequence></xs:complexType>
</xs:schema>`,
      "utf8",
    );
    const commonXml = `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/cmn">
  <xs:simpleType name="Money"><xs:restriction base="xs:integer"><xs:maxInclusive value="9999999999999999"/></xs:restriction></xs:simpleType>
</xs:schema>`;
    fs.writeFileSync(commonPath, commonXml, "utf8");
    fs.writeFileSync(altCommonPath, commonXml, "utf8");
    fs.writeFileSync(badZipPath, Buffer.from("not a valid zip archive"));
    fs.writeFileSync(
      apiKeySpecPath,
      JSON.stringify({
        openapi: "3.2.1",
        info: { title: "QueryAuth", version: "1.0.0" },
        servers: [{ url: "https://q.example.test" }],
        components: {
          securitySchemes: {
            qKey: { type: "apiKey", in: "query", name: "api_key" },
          },
        },
        paths: {
          "/items": {
            get: {
              operationId: "listItems",
              security: [{ qKey: [] }],
              responses: { 200: { description: "ok" } },
            },
          },
        },
      }),
      "utf8",
    );
    fs.writeFileSync(
      xmlSpecPath,
      JSON.stringify({
        openapi: "3.2.1",
        info: { title: "SoapEcho", version: "1.0.0" },
        servers: [{ url: "https://soap.example.test" }],
        paths: {
          "/ws": {
            post: {
              operationId: "sendXml",
              requestBody: {
                required: true,
                content: {
                  "application/xml": {
                    schema: {
                      type: "object",
                      required: ["id"],
                      properties: { id: { type: "string" } },
                    },
                  },
                },
              },
              responses: { 200: { description: "ok" } },
            },
          },
        },
      }),
      "utf8",
    );
    fs.writeFileSync(
      oas32SpecPath,
      JSON.stringify({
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
      }),
      "utf8",
    );
    const manyPaths = {};
    for (let i = 0; i < 215; i++) {
      manyPaths[`/items/${String(i).padStart(3, "0")}`] = {
        get: { operationId: `getItem${i}`, responses: { 200: { description: "ok" } } },
      };
    }
    fs.writeFileSync(
      manyOpsSpecPath,
      JSON.stringify({
        openapi: "3.2.1",
        info: { title: "ManyOps", version: "1.0.0" },
        paths: manyPaths,
      }),
      "utf8",
    );

    const srv = await startInspectorServer({ bundleDir, wasmPath, port: 0 });
    server = srv.server;
    const launched = await launchChrome(chromeBin, path.join(tmpDir, "profile"));
    proc = launched.proc;
    ws = new WebSocket(launched.wsUrl);
    await new Promise((resolve, reject) => {
      ws.addEventListener("open", resolve, { once: true });
      ws.addEventListener("error", reject, { once: true });
    });

    cdp = new CdpSession(ws);
    const { targetId } = await cdp.send("Target.createTarget", { url: "about:blank" });
    const attached = await cdp.send("Target.attachToTarget", { targetId, flatten: true });
    sessionId = attached.sessionId;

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
    await cdp.send("Page.navigate", { url: srv.url }, sessionId);
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "READY"`,
      "apic.wasm ready badge",
      20000,
    );
  });

  after(() => {
    try {
      ws?.close();
    } catch {
      // Ignore close race.
    }
    proc?.kill("SIGKILL");
    server?.close();
    if (tmpDir) fs.rmSync(tmpDir, { recursive: true, force: true });
  });

  it("desktop topbar revamp, 3-state theme, density, sash drag/reset & popover", async () => {
    // 3 non-overlapping columns & 2 hairline sashes
    const geo = await evalValue(
      cdp,
      sessionId,
      `(() => {
        const stage = document.querySelector('lay-ar[data-tiled="true"]');
        const rect = (el) => {
          const r = el.getBoundingClientRect();
          return {
            left: r.left,
            right: r.right,
            top: r.top,
            bottom: r.bottom,
            width: r.width,
            height: r.height,
          };
        };
        const panes = Array.from(stage?.querySelectorAll(":scope > section[data-pane]") || [])
          .map(rect)
          .sort((a, b) => a.left - b.left);
        const sashes = Array.from(stage?.querySelectorAll(':scope > div[data-lay-sash="x"]') || [])
          .map(rect)
          .sort((a, b) => a.left - b.left);
        return { panes, sashes };
      })()`,
    );
    assert.equal(geo.panes.length, 3);
    assert.equal(geo.sashes.length, 2);
    assert.ok(geo.panes[0].right <= geo.panes[1].left + 2, JSON.stringify(geo.panes));
    assert.ok(geo.panes[1].right <= geo.panes[2].left + 2, JSON.stringify(geo.panes));

    // Drag first hairline sash right by 80px and double-click to reset
    const sx = geo.sashes[0].left + geo.sashes[0].width / 2;
    const sy = geo.sashes[0].top + geo.sashes[0].height / 2;
    const origW = geo.panes[0].width;
    await cdp.send(
      "Input.dispatchMouseEvent",
      { type: "mousePressed", x: sx, y: sy, button: "left", clickCount: 1 },
      sessionId,
    );
    await cdp.send(
      "Input.dispatchMouseEvent",
      { type: "mouseMoved", x: sx + 80, y: sy, button: "left", buttons: 1 },
      sessionId,
    );
    await cdp.send(
      "Input.dispatchMouseEvent",
      { type: "mouseReleased", x: sx + 80, y: sy, button: "left", clickCount: 1 },
      sessionId,
    );
    const draggedW = await evalValue(
      cdp,
      sessionId,
      `document.querySelector('lay-ar section[data-pane="explorer"]')?.getBoundingClientRect().width || 0`,
    );
    assert.ok(
      draggedW > origW + 30,
      `expected sash drag to widen explorer: ${origW} -> ${draggedW}`,
    );

    await cdp.send(
      "Input.dispatchMouseEvent",
      { type: "mousePressed", x: sx + 80, y: sy, button: "left", clickCount: 2 },
      sessionId,
    );
    await cdp.send(
      "Input.dispatchMouseEvent",
      { type: "mouseReleased", x: sx + 80, y: sy, button: "left", clickCount: 2 },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `Math.abs((document.querySelector('lay-ar section[data-pane="explorer"]')?.getBoundingClientRect().width || 0) - ${origW}) < 8`,
      "sash double-click reset",
    );

    // 3-state SVG segmented theme control [sun | monitor | moon] and no standalone target toggle in topbar
    assert.equal(
      await evalValue(cdp, sessionId, `document.querySelectorAll("[data-target-toggle]").length`),
      0,
    );
    const themeSnap = await evalValue(
      cdp,
      sessionId,
      `Array.from(document.querySelectorAll("[data-theme-choice]")).map((b) => ({
        choice: b.dataset.themeChoice,
        label: b.getAttribute("aria-label") || "",
        html: b.innerHTML || "",
      }))`,
    );
    assert.deepEqual(
      themeSnap.map((t) => t.choice),
      ["light", "system", "dark"],
    );
    assert.equal(new Set(themeSnap.map((t) => t.html)).size, 3, "theme glyphs must be distinct");
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('[data-theme-choice="light"]')?.click()`,
    );
    assert.equal(
      await evalValue(cdp, sessionId, `document.documentElement.dataset.theme`),
      "light",
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('[data-theme-choice="dark"]')?.click()`,
    );
    assert.equal(await evalValue(cdp, sessionId, `document.documentElement.dataset.theme`), "dark");
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('[data-theme-choice="system"]')?.click()`,
    );
    assert.equal(
      await evalValue(
        cdp,
        sessionId,
        `document.querySelector('[data-theme-choice="system"]')?.getAttribute("aria-checked")`,
      ),
      "true",
    );

    // Density toggle removed; base root font is 1rem (16px)
    assert.equal(
      await evalValue(cdp, sessionId, `document.querySelectorAll("[data-density-toggle]").length`),
      0,
    );
    const rootFontPx = await evalValue(
      cdp,
      sessionId,
      `Number.parseFloat(getComputedStyle(document.documentElement).fontSize)`,
    );
    assert.ok(rootFontPx >= 15.5, `expected 1rem root font (>=16px), got ${rootFontPx}px`);

    // All top-right controls share a uniform 28px height
    const topHeights = await evalValue(
      cdp,
      sessionId,
      `Array.from(document.querySelectorAll(".top-right > *")).map((el) => Math.round(el.getBoundingClientRect().height))`,
    );
    assert.ok(
      topHeights.length === 3 && topHeights.every((h) => Math.abs(h - 28) <= 1),
      `expected uniform 28px top-right controls, got: ${JSON.stringify(topHeights)}`,
    );

    // No sidebar drawer, no H/V split toggle, no layout JSON textarea; Escape closes `⋯` popover
    assert.equal(
      await evalValue(cdp, sessionId, `document.querySelectorAll(".options-drawer").length`),
      0,
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('button[aria-label="More actions"]')?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `getComputedStyle(document.querySelector(".more-popover")).display !== "none"`,
      "More popover opens",
    );
    const popCheck = await evalValue(
      cdp,
      sessionId,
      `(() => {
        const p = document.querySelector(".more-popover");
        return {
          textareas: p?.querySelectorAll("textarea").length || 0,
          hasSplit: /H Split|V Split/i.test(p?.textContent || ""),
          hasOpfs: /OPFS/i.test(p?.textContent || ""),
        };
      })()`,
    );
    assert.equal(popCheck.textareas, 0);
    assert.equal(popCheck.hasSplit, false);
    assert.equal(popCheck.hasOpfs, true);
    await captureShot(cdp, sessionId, "01-more-popover.png");

    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "rawKeyDown", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 },
      sessionId,
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "keyUp", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `getComputedStyle(document.querySelector(".more-popover")).display === "none" && document.activeElement?.getAttribute("aria-label") === "More actions"`,
      "Escape closes popover & restores focus",
    );
  });

  it("demo BigInt validation, uncorrupted wire snippets, transparent invalid editor, focus retention & XML bypass", async () => {
    // Explorer header is pure navigation; JSON export & Semantic Diff live in More popover
    assert.equal(
      await evalValue(
        cdp,
        sessionId,
        `document.querySelectorAll(".explorer-pane .pane-head button").length`,
      ),
      0,
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('button[aria-label="More actions"]')?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `getComputedStyle(document.querySelector(".more-popover")).display !== "none"`,
      "More popover open for empty-base diff check",
    );
    assert.equal(
      await evalValue(
        cdp,
        sessionId,
        `document.querySelector('button[aria-label="Download normalized OpenAPI JSON"]')?.disabled`,
      ),
      true,
    );
    await clickButtonContaining(cdp, sessionId, "Semantic Diff");
    await clickButtonContaining(cdp, sessionId, "Run Semantic Diff");
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".diff-host .err-callout")?.textContent?.includes("Load a base specification")`,
      "empty-base Diff error callout",
    );
    await clickButtonContaining(cdp, sessionId, "Back to Contract");

    await clickButtonContaining(cdp, sessionId, "Load Demo Spec");
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "STRICT" && Boolean(document.querySelector("textarea.editor-input"))`,
      "Demo spec loaded",
    );
    const initialBodyVal = await evalValue(
      cdp,
      sessionId,
      `document.querySelector("textarea.editor-input")?.value || ""`,
    );
    assert.ok(
      initialBodyVal.includes('"merchant_ref"'),
      `expected populated textarea.editor-input.value on load, got: ${JSON.stringify(initialBodyVal)}`,
    );

    // Toast is non-blocking and pinned below the topbar
    const toastStyle = await evalValue(
      cdp,
      sessionId,
      `(() => {
        const t = document.querySelector(".toast");
        const s = getComputedStyle(t);
        return { pointerEvents: s.pointerEvents, top: Number.parseFloat(s.top) };
      })()`,
    );
    assert.equal(toastStyle.pointerEvents, "none");
    assert.ok(
      toastStyle.top >= 44 && toastStyle.top <= 70,
      `unexpected toast top: ${toastStyle.top}`,
    );

    // Verify arrows work immediately from body after load without clicking Explorer first
    await evalValue(cdp, sessionId, `document.activeElement?.blur?.()`);
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "rawKeyDown", key: "ArrowUp", code: "ArrowUp", windowsVirtualKeyCode: 38 },
      sessionId,
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "keyUp", key: "ArrowUp", code: "ArrowUp", windowsVirtualKeyCode: 38 },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `Boolean(document.activeElement?.classList?.contains("exp-row"))`,
      "ArrowUp from body focuses top Explorer row without click",
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "rawKeyDown", key: "ArrowRight", code: "ArrowRight", windowsVirtualKeyCode: 39 },
      sessionId,
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "keyUp", key: "ArrowRight", code: "ArrowRight", windowsVirtualKeyCode: 39 },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `Boolean(document.activeElement?.classList?.contains("type-pill-btn"))`,
      "ArrowRight into Contract focuses [> Money]",
    );
    const pillPair = await evalValue(
      cdp,
      sessionId,
      `(() => {
        const p = document.querySelector(".contract-pane .type-pill-btn");
        const j = p?.closest(".type-pill-group")?.querySelector(".icon-link-btn");
        return {
          pH: p ? Math.round(p.getBoundingClientRect().height) : 0,
          jH: j ? Math.round(j.getBoundingClientRect().height) : 0,
          activeIsPill: document.activeElement === p,
        };
      })()`,
    );
    assert.equal(pillPair.pH, 24, `expected 24px type pill height, got ${pillPair.pH}`);
    assert.equal(pillPair.jH, 24, `expected 24px jump button height, got ${pillPair.jH}`);
    assert.equal(pillPair.activeIsPill, true, "ArrowRight into Contract should focus [> Money]");
    // Expand [> Money] to verify enum values render as <code> chips
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector(".contract-pane .type-pill-btn")?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `Array.from(document.querySelectorAll(".contract-pane code.enum-chip")).some((el) => el.textContent === "IDR")`,
      "Money enum values rendered as <code> chips",
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector(".contract-pane .type-pill-btn")?.click()`,
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector(".contract-pane .type-pill-btn")?.focus()`,
    );

    // ArrowRight steps from [> Money] to sibling [↗]; ArrowLeft steps back; second ArrowLeft returns to Explorer
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "rawKeyDown", key: "ArrowRight", code: "ArrowRight", windowsVirtualKeyCode: 39 },
      sessionId,
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "keyUp", key: "ArrowRight", code: "ArrowRight", windowsVirtualKeyCode: 39 },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `Boolean(document.activeElement?.classList?.contains("icon-link-btn"))`,
      "ArrowRight on [> Money] steps to sibling [↗] button",
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "rawKeyDown", key: "ArrowLeft", code: "ArrowLeft", windowsVirtualKeyCode: 37 },
      sessionId,
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "keyUp", key: "ArrowLeft", code: "ArrowLeft", windowsVirtualKeyCode: 37 },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `Boolean(document.activeElement?.classList?.contains("type-pill-btn"))`,
      "ArrowLeft on [↗] steps back to [> Money]",
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "rawKeyDown", key: "ArrowLeft", code: "ArrowLeft", windowsVirtualKeyCode: 37 },
      sessionId,
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "keyUp", key: "ArrowLeft", code: "ArrowLeft", windowsVirtualKeyCode: 37 },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `Boolean(document.querySelector(".explorer-pane")?.contains(document.activeElement))`,
      "Second ArrowLeft returns focus from Contract to Explorer",
    );

    // Clicking [↗] on Money pushes hash history without mutating pathname, and history.back() restores POST /orders
    const beforeLoc = await evalValue(
      cdp,
      sessionId,
      `({ path: location.pathname, op: document.querySelector(".contract-pane .pane-op-path")?.textContent?.trim() || "" })`,
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector(".contract-pane .icon-link-btn")?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".contract-pane .pane-op-path")?.textContent?.trim() === "Money" && location.hash.includes("schema%3AMoney")`,
      "Jump button navigates to Money schema and pushes hash state",
    );
    assert.equal(
      await evalValue(cdp, sessionId, `location.pathname`),
      beforeLoc.path,
      "pushState must never mutate location.pathname",
    );
    await evalValue(cdp, sessionId, `window.history.back()`);
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".contract-pane .pane-op-path")?.textContent?.trim() === ${JSON.stringify(beforeLoc.op)} && Boolean(document.querySelector('input[aria-label^="Auth credential"]')) && Boolean(document.querySelector("textarea.editor-input"))`,
      "Browser history.back() restores prior operation and composer inputs",
    );

    await setControlValue(cdp, sessionId, 'input[aria-label^="Auth credential"]', "tok_secret_a");
    await setControlValue(
      cdp,
      sessionId,
      'input[aria-label="header parameter Idempotency-Key"]',
      "0195f4c0-7e00-7000-8000-1a2b3c4d5e6f",
    );
    await setControlValue(
      cdp,
      sessionId,
      "textarea.editor-input",
      '{\n  "merchant_ref": "INV-1",\n  "total": {\n    "currency": "IDR",\n    "amount_minor": 9999999999999999\n  }\n}',
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".ok-pill")?.textContent?.includes("Request matches contract")`,
      "BigInt valid request",
    );
    for (const tab of ["http", "curl", "fetch"]) {
      await evalValue(cdp, sessionId, `document.querySelector('[data-wire="${tab}"]')?.click()`);
      await waitForExpr(
        cdp,
        sessionId,
        `document.querySelector(".wire-host")?.textContent?.includes("9999999999999999")`,
        `${tab} preserves BigInt`,
      );
      if (tab === "http") {
        assert.equal(
          await evalValue(
            cdp,
            sessionId,
            `Boolean(document.querySelector(".wire-bar button.primary-btn")) && document.querySelectorAll(".composer-pane .pane-head button:not(.mobile-only)").length === 0`,
          ),
          true,
          "Copy button must sit right-aligned in .wire-bar with clean COMPOSER header",
        );
        const httpHead = await evalValue(
          cdp,
          sessionId,
          `({
            verb: document.querySelector(".wire-host .wire-method")?.textContent?.trim() || "",
            path: document.querySelector(".wire-host .tk-path")?.textContent?.trim() || "",
          })`,
        );
        assert.equal(httpHead.verb, "POST");
        assert.ok(
          httpHead.path.startsWith("/"),
          `HTTP wire path should highlight boldly: ${JSON.stringify(httpHead)}`,
        );
      }
      if (tab === "curl") {
        const curlTokens = await evalValue(
          cdp,
          sessionId,
          `({
            kw: document.querySelectorAll(".wire-host .tk-kw").length,
            attr: document.querySelectorAll(".wire-host .tk-attr").length,
            key: document.querySelectorAll(".wire-host .tk-key").length,
            num: document.querySelectorAll(".wire-host .tk-num").length,
          })`,
        );
        assert.ok(
          curlTokens.kw >= 2,
          `CURL should highlight curl + method: ${JSON.stringify(curlTokens)}`,
        );
        assert.ok(
          curlTokens.attr >= 3,
          `CURL should highlight flags: ${JSON.stringify(curlTokens)}`,
        );
        assert.ok(
          curlTokens.key >= 2,
          `CURL should highlight header/JSON keys: ${JSON.stringify(curlTokens)}`,
        );
        assert.ok(
          curlTokens.num >= 1,
          `CURL should highlight JSON numbers: ${JSON.stringify(curlTokens)}`,
        );
      }
    }
    // FETCH highlights JS syntax while keeping >53-bit BigInt in a raw template literal
    const fetchCheck = await evalValue(
      cdp,
      sessionId,
      `({
        kwCount: document.querySelectorAll(".wire-host .tk-kw").length,
        hasStringify: document.querySelector(".wire-host")?.textContent?.includes("JSON.stringify(") || false,
      })`,
    );
    assert.ok(fetchCheck.kwCount >= 2, "FETCH snippet should highlight JS keywords");
    assert.equal(fetchCheck.hasStringify, false, ">53-bit BigInt body must not use JSON.stringify");

    // Inline struct expansion in Contract pane resolves Money -> currency, amount_minor
    await evalValue(
      cdp,
      sessionId,
      `Array.from(document.querySelectorAll(".contract-pane .type-pill-btn")).find((b) => b.textContent?.includes("Money"))?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".contract-pane .schema-nested")?.textContent?.includes("amount_minor")`,
      "inline Money struct expansion",
    );

    // Equivalent CLI moved out of Composer into More popover
    assert.equal(
      await evalValue(
        cdp,
        sessionId,
        `document.querySelectorAll(".composer-pane .cli-box").length`,
      ),
      0,
    );
    assert.ok(
      (await evalValue(
        cdp,
        sessionId,
        `document.querySelectorAll(".more-popover .cli-line").length`,
      )) >= 2,
      "Equivalent CLI should be available in More popover",
    );

    // Zero form fields without id or name
    const unnamedCount = await evalValue(
      cdp,
      sessionId,
      `Array.from(document.querySelectorAll("input, select, textarea")).filter((el) => !el.id && !el.name).length`,
    );
    assert.equal(unnamedCount, 0, "every form field must have id or name");
    await captureShot(cdp, sessionId, "02-demo-valid.png");

    // Overflow BigInt + invalid UUID + transparent textarea background + scrollbar-gutter parity
    await setControlValue(
      cdp,
      sessionId,
      'input[aria-label="header parameter Idempotency-Key"]',
      "not-a-uuid",
    );
    await setControlValue(
      cdp,
      sessionId,
      "textarea.editor-input",
      '{\n  "merchant_ref": "INV-1",\n  "total": {\n    "currency": "IDR",\n    "amount_minor": 10000000000000000\n  }\n}',
    );
    await waitForExpr(
      cdp,
      sessionId,
      `Boolean(document.querySelector(".editor-backdrop .sq-err")) && document.querySelector(".diag-card.is-err")?.textContent?.includes("<= 9999999999999999")`,
      "BigInt overflow diagnostic",
    );
    const editorStyles = await evalValue(
      cdp,
      sessionId,
      `(() => {
        const ta = document.querySelector("textarea.editor-input");
        const bd = document.querySelector(".editor-backdrop");
        return {
          taBg: getComputedStyle(ta).backgroundColor,
          taGutter: getComputedStyle(ta).scrollbarGutter,
          bdGutter: getComputedStyle(bd).scrollbarGutter,
          sqText: document.querySelector(".editor-backdrop .sq-err")?.textContent || "",
        };
      })()`,
    );
    assert.equal(editorStyles.taBg, "rgba(0, 0, 0, 0)", "invalid textarea must stay transparent");
    assert.equal(editorStyles.taGutter, "stable");
    assert.equal(editorStyles.bdGutter, "stable");
    assert.equal(editorStyles.sqText, "10000000000000000");

    // Clicking diag card selects exact textarea range
    await evalValue(cdp, sessionId, `document.querySelector(".diag-card.is-err")?.click()`);
    const selText = await evalValue(
      cdp,
      sessionId,
      `(() => { const ta = document.querySelector("textarea.editor-input"); return ta.value.slice(ta.selectionStart, ta.selectionEnd); })()`,
    );
    assert.equal(selText, "10000000000000000");

    // Duplicate key detection
    await setControlValue(
      cdp,
      sessionId,
      "textarea.editor-input",
      '{"merchant_ref":"A","merchant_ref":"B","total":{"currency":"IDR","amount_minor":1}}',
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".diag-card.is-err")?.textContent?.includes("Duplicate key")`,
      "Duplicate JSON key diagnostic",
    );
    await captureShot(cdp, sessionId, "03-validation-err.png");

    // Outcome toggle preserves keyboard focus
    await evalValue(
      cdp,
      sessionId,
      `(() => { const b = document.querySelectorAll(".outcome-toggle")[1]; b.focus(); b.click(); })()`,
    );
    const focusKept = await evalValue(
      cdp,
      sessionId,
      `document.activeElement === document.querySelectorAll(".outcome-toggle")[1]`,
    );
    assert.equal(focusKept, true, "outcome toggle must retain keyboard focus");

    // apiKey in query auth + zero cross-spec authValue leak
    await setFileInput(cdp, sessionId, [apiKeySpecPath]);
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-spec")?.textContent?.includes("QueryAuth") || document.querySelector(".entry-select")?.value?.includes("apikey.json")`,
      "QueryAuth spec loaded",
    );
    assert.equal(
      await evalValue(
        cdp,
        sessionId,
        `document.querySelector('input[aria-label^="Auth credential"]')?.value`,
      ),
      "",
      "authValue must clear when switching specs",
    );
    await setControlValue(cdp, sessionId, 'input[aria-label^="Auth credential"]', "k_demo_99");
    await evalValue(cdp, sessionId, `document.querySelector('[data-wire="http"]')?.click()`);
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".wire-host")?.textContent?.includes("api_key=k_demo_99")`,
      "apiKey query param emitted in HTTP snippet",
    );

    // XML/SOAP payload bypasses JSON validation and flags unclosed tags
    await setFileInput(cdp, sessionId, [xmlSpecPath]);
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector("textarea.editor-input")?.getAttribute("aria-label")?.includes("xml")`,
      "XML spec loaded",
    );
    await setControlValue(
      cdp,
      sessionId,
      "textarea.editor-input",
      "<Envelope><idzz>abc</idzz></Envelope>",
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".diag-card.is-err")?.textContent?.includes('Missing required field "id"') && !document.querySelector(".ok-pill")`,
      "XML renamed required element fails schema contract",
    );
    await setControlValue(cdp, sessionId, "textarea.editor-input", "<Envelope><Body></Envelope>");
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".diag-card.is-err")?.textContent?.includes("Mismatched") && document.querySelectorAll(".editor-backdrop .tk-tag").length >= 2`,
      "XML mismatch diagnostic + XML syntax tokens",
    );

    // Switch back to Demo in Light theme for visual shot
    await evalValue(cdp, sessionId, `document.querySelector('[data-theme-toggle]')?.click()`);
  });

  it("resolver DAG deduplicates ref: prefix, supports all 4 recovery actions, and rejects bad zips", async () => {
    await setFileInput(cdp, sessionId, [fragPath]);
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "MISSING · 1" && Boolean(document.querySelector('[data-davis="chart graph"]'))`,
      "Strict missing ref DAG",
    );

    const dagMeta = await evalValue(
      cdp,
      sessionId,
      `(() => {
        const label = Array.from(document.querySelectorAll(".section-label"))
          .find((el) => el.textContent?.includes("FAILURE-ONLY DAG"))?.textContent || "";
        const nodes = Array.from(document.querySelectorAll(".dag-node")).map((n) => ({
          missing: n.classList.contains("is-missing"),
          label: n.querySelector(".dag-node-label")?.textContent || "",
        }));
        return { label, nodes };
      })()`,
    );
    assert.match(dagMeta.label, /\(2 nodes · 1 edge\)/, `orphan node leaked: ${dagMeta.label}`);
    assert.equal(dagMeta.nodes.filter((n) => n.missing && n.label === "Common.xsd").length, 1);
    await captureShot(cdp, sessionId, "04-dag-missing.png");

    // Verify recovery paste draft survives unrelated store changes (like cycling theme)
    await setControlValue(cdp, sessionId, "textarea.paste-area", "<!-- draft -->");
    await evalValue(cdp, sessionId, `document.querySelector("[data-theme-toggle]")?.click()`);
    assert.equal(
      await evalValue(cdp, sessionId, `document.querySelector("textarea.paste-area")?.value`),
      "<!-- draft -->",
      "paste draft must survive unrelated UI updates",
    );

    // 1. Skip & Partial
    await clickButtonContaining(cdp, sessionId, "Skip & Partial");
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "PARTIAL · 1"`,
      "PARTIAL · 1 badge",
    );

    // 2. Manual Alias (upload alt/Common.xsd -> map alias -> healed STRICT)
    await setFileInput(cdp, sessionId, [altCommonPath]);
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "STRICT"`,
      "Auto-resolved or healed via Common.xsd upload",
    );

    // Entry switcher appears with >1 spec file loaded
    assert.equal(
      await evalValue(cdp, sessionId, `!document.querySelector(".entry-select")?.hidden`),
      true,
    );

    // Corrupt zip produces error toast without wiping current STRICT state
    await setFileInput(cdp, sessionId, [badZipPath]);
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".toast")?.dataset?.kind === "err"`,
      "corrupt zip error toast",
    );
    assert.equal(
      await evalValue(cdp, sessionId, `document.querySelector(".top-status")?.textContent`),
      "STRICT",
    );

    // Reset to strict + test explicit alias mapping + inline paste on a clean workspace
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('button[aria-label="More actions"]')?.click()`,
    );
    await clickButtonContaining(cdp, sessionId, "Clear Workspace");
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "READY"`,
      "Workspace cleared",
    );

    await setFileInput(cdp, sessionId, [fragPath]);
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "MISSING · 1"`,
      "missing ref after clear",
    );
    await setControlValue(
      cdp,
      sessionId,
      "textarea.paste-area",
      fs.readFileSync(commonPath, "utf8"),
    );
    await clickButtonContaining(cdp, sessionId, "Save Paste & Reload");
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "STRICT"`,
      "Inline paste healed to STRICT",
    );
  });

  it("diff view, OAS export target, remote fetch refusal, worker recycle & mobile 3-step view flow", async () => {
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('button[aria-label="More actions"]')?.click()`,
    );
    await clickButtonContaining(cdp, sessionId, "Semantic Diff");
    await setControlValue(cdp, sessionId, "textarea.diff-area", "{not-json");
    await clickButtonContaining(cdp, sessionId, "Run Semantic Diff");
    await waitForExpr(
      cdp,
      sessionId,
      `Boolean(document.querySelector(".diff-host .err-callout"))`,
      "invalid diff head error",
    );

    // Export target segmented switch [OAS [3.1] [3.2]] inside More popover updates CLI command
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('button[aria-label="More actions"]')?.click()`,
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('[data-export-target="3.1"]')?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector('[data-export-target="3.1"]')?.getAttribute("aria-pressed") === "true" && document.querySelector(".more-popover .cli-line")?.textContent?.includes("openapi@3.1")`,
      "OAS 3.1 export target active and CLI synced",
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('button[aria-label="More actions"]')?.click()`,
    );

    // Remote URL fetch is collapsed by default inside <details> and still denies HTTP without opt-in
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('button[aria-label="More actions"]')?.click()`,
    );
    assert.equal(
      await evalValue(cdp, sessionId, `Boolean(document.querySelector(".pop-details")?.open)`),
      false,
      "Remote URL fetch disclosure should start collapsed",
    );
    await evalValue(cdp, sessionId, `document.querySelector(".pop-details summary")?.click()`);
    await setControlValue(
      cdp,
      sessionId,
      'input[aria-label="Remote specification URL"]',
      "https://example.test/openapi.json",
    );
    await clickButtonContaining(cdp, sessionId, "Fetch URL");
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".toast")?.textContent?.includes("denied")`,
      "remote HTTP fetch refused without opt-in",
    );

    // Recycle WASM cleanly resets active UI state while preserving OPFS
    await clickButtonContaining(cdp, sessionId, "Recycle WASM");
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "READY"`,
      "worker recycle resets UI to READY",
    );

    // Clear Workspace (RAM + OPFS) so frag.xsd enters MISSING · 1 without prior healed files
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('button[aria-label="More actions"]')?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `getComputedStyle(document.querySelector(".more-popover")).display !== "none"`,
      "More popover open before Clear Workspace",
    );
    await clickButtonContaining(cdp, sessionId, "Clear Workspace");
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".toast")?.textContent?.includes("Workspace cleared") && Boolean(document.querySelector("#apic-entry-select")?.hidden)`,
      "Clear Workspace wipes OPFS before frag.xsd upload",
    );

    // Reload frag.xsd & verify mobile 390x844 3-step view flow + TB DAG + zero overflow
    await setFileInput(cdp, sessionId, [fragPath]);
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "MISSING · 1"`,
      "frag.xsd missing before mobile resize",
    );
    await cdp.send(
      "Emulation.setDeviceMetricsOverride",
      { width: 390, height: 844, deviceScaleFactor: 2, mobile: true },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `Array.from(document.querySelectorAll('div[data-lay-sash]')).every((s) => getComputedStyle(s).display === "none")`,
      "mobile hides hairline sashes",
    );
    await waitForExpr(
      cdp,
      sessionId,
      `(() => {
        const g = document.querySelector(".dag-canvas");
        const nodes = Array.from(document.querySelectorAll(".dag-node"));
        if (!g || nodes.length !== 2) return false;
        const gr = g.getBoundingClientRect();
        return nodes.every((n) => n.getBoundingClientRect().right <= gr.right + 2);
      })()`,
      "mobile DAG fits inside container width",
    );
    const mobileDagView = await evalValue(
      cdp,
      sessionId,
      `({
        view: document.querySelector(".app-shell")?.dataset.mobileView,
        visiblePanes: Array.from(document.querySelectorAll('lay-ar > section[data-pane]'))
          .filter((el) => getComputedStyle(el).display !== "none")
          .map((el) => el.getAttribute("data-pane")),
        scrollWidth: document.documentElement.scrollWidth,
      })`,
    );
    assert.equal(mobileDagView.view, "contract");
    assert.deepEqual(mobileDagView.visiblePanes, ["contract"]);
    assert.ok(
      mobileDagView.scrollWidth <= 391,
      `mobile horizontal overflow: ${mobileDagView.scrollWidth}`,
    );

    // Load a valid spec and walk Contract -> Explorer -> Contract -> Composer -> Contract
    await setFileInput(cdp, sessionId, [apiKeySpecPath]);
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "STRICT" && Boolean(document.querySelector('[data-mobile-nav="composer"]'))`,
      "mobile contract view shows Compose button",
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('[data-mobile-nav="explorer"]')?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".app-shell")?.dataset.mobileView === "explorer" && getComputedStyle(document.querySelector('section[data-pane="explorer"]')).display === "flex"`,
      "mobile navigated to Explorer",
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('.exp-row[data-key^="operation:"]')?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".app-shell")?.dataset.mobileView === "contract"`,
      "mobile tapping Explorer row opens Contract",
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('[data-mobile-nav="composer"]')?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".app-shell")?.dataset.mobileView === "composer" && getComputedStyle(document.querySelector('section[data-pane="composer"]')).display === "flex"`,
      "mobile navigated to Composer",
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('[data-mobile-nav="contract"]')?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".app-shell")?.dataset.mobileView === "contract"`,
      "mobile back to Contract from Composer",
    );
    await captureShot(cdp, sessionId, "05-mobile-stack.png");
  });

  it("supports OpenAPI 3.2 additionalOperations/querystring/cookie/OAuth2, JSON export & >200 pagination", async () => {
    await cdp.send(
      "Emulation.setDeviceMetricsOverride",
      { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false },
      sessionId,
    );
    await setFileInput(cdp, sessionId, [oas32SpecPath]);
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".contract-pane .pane-head")?.textContent?.includes("PURGE") && document.querySelector(".contract-pane .pane-op-path")?.textContent === "/cache"`,
      "additionalOperations PURGE selected in contract header",
    );
    await setControlValue(cdp, sessionId, 'input[aria-label^="Auth credential"]', "oauth_tok_1");
    await setControlValue(
      cdp,
      sessionId,
      'input[aria-label="querystring parameter rawFilter"]',
      "tag=hot&v=2",
    );
    await setControlValue(cdp, sessionId, 'input[aria-label="cookie parameter region"]', "id-jk");
    await evalValue(cdp, sessionId, `document.querySelector('[data-wire="http"]')?.click()`);
    await waitForExpr(
      cdp,
      sessionId,
      `(() => {
        const txt = document.querySelector(".wire-host")?.textContent || "";
        return (
          txt.includes("PURGE /cache?tag=hot&v=2 HTTP/1.1") &&
          txt.includes("Authorization: Bearer oauth_tok_1") &&
          txt.includes("Cookie: region=id-jk")
        );
      })()`,
      "OAuth2 Bearer + querystring + cookie HTTP snippet",
    );

    // Switch security scheme to cookieKey and verify auth cookie emission
    await callOnDocument(
      cdp,
      sessionId,
      `function () {
        const sel = this.querySelector('select[aria-label="Auth security scheme"]');
        if (!sel) throw new Error("missing auth scheme select");
        sel.value = "cookieKey";
        sel.dispatchEvent(new Event("change", { bubbles: true }));
      }`,
      [],
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".wire-host")?.textContent?.includes("Cookie: sid=oauth_tok_1; region=id-jk")`,
      "apiKey cookie auth switched cleanly",
    );

    // Verify canonical OAS 3.2 classifier chips, disabled 0-count WEBHOOKS, SERVER/SECURITY badges, op-id-chip & Ctrl+K/Esc
    const explorerBadges = await evalValue(
      cdp,
      sessionId,
      `({
        srvText: document.querySelector('.exp-row[data-key="srv:0"] .badge')?.textContent?.trim() || "",
        opsLabel: document.querySelector('.classifier-pill[data-group="operations"]')?.textContent?.trim() || "",
        secLabel: document.querySelector('.classifier-pill[data-group="auth"]')?.textContent?.trim() || "",
        hooksDisabled: Boolean(document.querySelector('.classifier-pill[data-group="webhooks"]')?.disabled),
        srvCount: document.querySelector('.classifier-pill[data-group="endpoints"] .pill-count')?.textContent?.trim() || "",
        opIdChip: document.querySelector('.contract-pane .op-id-chip')?.textContent?.trim() || "",
        topSpecVisible: !document.querySelector(".top-spec")?.hidden && Boolean(document.querySelector(".top-spec")?.textContent?.trim()),
      })`,
    );
    assert.equal(explorerBadges.srvText, "SERVER");
    assert.ok(
      explorerBadges.opsLabel.includes("OPERATIONS") && explorerBadges.opsLabel.includes("1"),
    );
    assert.ok(explorerBadges.secLabel.includes("SECURITY"));
    assert.equal(explorerBadges.hooksDisabled, true, "0-count WEBHOOKS chip must be disabled");
    assert.equal(explorerBadges.srvCount, "1");
    assert.ok(
      explorerBadges.opIdChip.length > 0,
      "operationId chip should render in contract body",
    );
    assert.equal(
      explorerBadges.topSpecVisible,
      true,
      "spec title/version must stay visible alongside entrySelect",
    );

    // Ctrl+K focuses search input; Escape clears query then blurs
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "rawKeyDown", key: "k", code: "KeyK", modifiers: 2, windowsVirtualKeyCode: 75 },
      sessionId,
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "keyUp", key: "k", code: "KeyK", modifiers: 2, windowsVirtualKeyCode: 75 },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.activeElement?.id === "apic-explorer-search" && document.querySelector(".search-kbd")?.textContent === "Esc"`,
      "Ctrl+K focuses Explorer search and toggles badge to Esc",
    );
    await setControlValue(cdp, sessionId, "#apic-explorer-search", "cache");
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "rawKeyDown", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 },
      sessionId,
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "keyUp", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector("#apic-explorer-search")?.value === ""`,
      "Escape clears search input",
    );
    // ArrowDown from search enters Explorer rows; ArrowRight moves focus to Contract; ArrowLeft returns to Explorer
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "rawKeyDown", key: "ArrowDown", code: "ArrowDown", windowsVirtualKeyCode: 40 },
      sessionId,
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "keyUp", key: "ArrowDown", code: "ArrowDown", windowsVirtualKeyCode: 40 },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `Boolean(document.activeElement?.classList?.contains("exp-row")) && document.querySelector(".search-kbd")?.textContent !== "Esc"`,
      "ArrowDown moves from search to Explorer row and restores shortcut badge",
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "rawKeyDown", key: "ArrowRight", code: "ArrowRight", windowsVirtualKeyCode: 39 },
      sessionId,
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "keyUp", key: "ArrowRight", code: "ArrowRight", windowsVirtualKeyCode: 39 },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `Boolean(document.querySelector(".contract-pane")?.contains(document.activeElement))`,
      "ArrowRight hands focus from Explorer to Contract",
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "rawKeyDown", key: "ArrowLeft", code: "ArrowLeft", windowsVirtualKeyCode: 37 },
      sessionId,
    );
    await cdp.send(
      "Input.dispatchKeyEvent",
      { type: "keyUp", key: "ArrowLeft", code: "ArrowLeft", windowsVirtualKeyCode: 37 },
      sessionId,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `Boolean(document.querySelector(".explorer-pane")?.contains(document.activeElement))`,
      "ArrowLeft returns focus from Contract to Explorer",
    );

    // Export normalized JSON button in More popover triggers download toast cleanly
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('button[aria-label="More actions"]')?.click()`,
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('[data-export-target="3.2"]')?.click()`,
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('button[aria-label="Download normalized OpenAPI JSON"]')?.click()`,
    );
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".toast")?.textContent?.includes("Downloaded oas32.openapi.json")`,
      "normalized JSON export toast",
    );
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('button[aria-label="More actions"]')?.click()`,
    );

    // >200 operations pagination via Load more button
    await setFileInput(cdp, sessionId, [manyOpsSpecPath]);
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelectorAll(".exp-row").length === 200 && document.querySelector(".explorer-meta")?.textContent?.includes("200 of 215 shown") && document.querySelector(".explorer-footer")?.textContent?.includes("15 remaining")`,
      "explorer pagination shows 200 of 215",
    );
    await clickButtonContaining(cdp, sessionId, "Load more");
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelectorAll(".exp-row").length === 215 && document.querySelector(".explorer-footer")?.hidden === true`,
      "Load more appends remaining 15 rows",
    );
  });

  it("boots cleanly under /inspector/ subpath and restores OPFS workspace across Page.reload", async () => {
    const subSrv = await startInspectorServer({
      bundleDir,
      wasmPath,
      basePath: "/inspector",
      port: 0,
    });
    try {
      await cdp.send("Page.navigate", { url: subSrv.url }, sessionId);
      await waitForExpr(
        cdp,
        sessionId,
        `location.pathname === "/inspector/" && document.querySelector(".top-status")?.textContent === "READY"`,
        "subpath /inspector/ READY",
      );

      // OPFS persistence is ON by default; upload spec, navigate, and hard-reload the page
      const defaultPersist = await evalValue(
        cdp,
        sessionId,
        `Boolean(document.querySelector("#apic-opfs-persist")?.checked)`,
      );
      assert.equal(defaultPersist, true, "OPFS persistence should default to ON");
      await setFileInput(cdp, sessionId, [apiKeySpecPath]);
      await waitForExpr(
        cdp,
        sessionId,
        `document.querySelector(".top-status")?.textContent === "STRICT" && Boolean(document.querySelector(".exp-row.is-selected")?.dataset?.key)`,
        "spec persisted and selected row rendered under OPFS",
      );
      await evalValue(
        cdp,
        sessionId,
        `(() => {
          const rows = Array.from(document.querySelectorAll(".exp-row"));
          if (rows.length > 1) rows[1].click();
        })()`,
      );
      await waitForExpr(
        cdp,
        sessionId,
        `Boolean(document.querySelector(".exp-row.is-selected")?.dataset?.key)`,
        "selected row settled before reload",
      );
      const beforeKey = await evalValue(
        cdp,
        sessionId,
        `document.querySelector(".exp-row.is-selected")?.dataset?.key || ""`,
      );
      assert.ok(beforeKey, "expected selected row before reload");

      await cdp.send("Page.reload", { ignoreCache: true }, sessionId);
      await waitForExpr(
        cdp,
        sessionId,
        `document.querySelector(".top-status")?.textContent === "STRICT" && (document.querySelector(".exp-row.is-selected")?.dataset?.key || "") === ${JSON.stringify(beforeKey)}`,
        "workspace and selected row auto-restored across Page.reload",
      );

      // Clear Workspace wipes both RAM and OPFS cleanly
      await evalValue(
        cdp,
        sessionId,
        `document.querySelector('button[aria-label="More actions"]')?.click()`,
      );
      await clickButtonContaining(cdp, sessionId, "Clear Workspace");
      await waitForExpr(
        cdp,
        sessionId,
        `document.querySelector(".top-status")?.textContent === "READY"`,
        "Clear Workspace resets to READY",
      );
      await cdp.send("Page.reload", { ignoreCache: true }, sessionId);
      await waitForExpr(
        cdp,
        sessionId,
        `document.querySelector(".top-status")?.textContent === "READY" && Boolean(document.querySelector("#apic-entry-select")?.hidden)`,
        "OPFS stays empty after Clear Workspace and reload",
      );
    } finally {
      subSrv.server.close();
    }
  });

  it("zero console errors, page errors, or HTTP >= 400", () => {
    assert.deepEqual(pageErrors, [], `Unhandled page errors: ${pageErrors.join(" | ")}`);
    assert.deepEqual(consoleErrors, [], `Console errors: ${consoleErrors.join(" | ")}`);
    assert.deepEqual(httpFailures, [], `HTTP failures: ${httpFailures.join(" | ")}`);
  });
});
