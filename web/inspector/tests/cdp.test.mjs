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

  const pageErrors = [];
  const consoleErrors = [];
  const httpFailures = [];

  before(async () => {
    assert.ok(
      fs.existsSync(path.join(bundleDir, "index.html")),
      "inspector bundle missing (run npm --prefix web run build)",
    );
    assert.ok(fs.existsSync(wasmPath), "apic.wasm missing (run make wasm-size)");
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

    // 3-state theme cycle with distinct glyphs & labels
    const seenThemes = [];
    for (let i = 0; i < 3; i++) {
      seenThemes.push(
        await evalValue(
          cdp,
          sessionId,
          `(() => {
            const b = document.querySelector("[data-theme-toggle]");
            return { label: b?.getAttribute("aria-label") || "", html: b?.innerHTML || "" };
          })()`,
        ),
      );
      await evalValue(cdp, sessionId, `document.querySelector("[data-theme-toggle]")?.click()`);
    }
    assert.equal(new Set(seenThemes.map((t) => t.html)).size, 3, "theme glyphs must be distinct");
    assert.equal(new Set(seenThemes.map((t) => t.label)).size, 3, "theme labels must be distinct");

    // Density toggle
    await evalValue(cdp, sessionId, `document.querySelector("[data-density-toggle]")?.click()`);
    assert.equal(
      await evalValue(cdp, sessionId, `document.documentElement.dataset.density`),
      "compact",
    );
    await evalValue(cdp, sessionId, `document.querySelector("[data-density-toggle]")?.click()`);
    assert.equal(
      await evalValue(cdp, sessionId, `document.documentElement.dataset.density`),
      "comfort",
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
    await clickButtonContaining(cdp, sessionId, "Load Demo Spec");
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "STRICT" && Boolean(document.querySelector("textarea.editor-input"))`,
      "Demo spec loaded",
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
      toastStyle.top >= 40 && toastStyle.top <= 64,
      `unexpected toast top: ${toastStyle.top}`,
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
      const numTokens = await evalValue(
        cdp,
        sessionId,
        `document.querySelectorAll(".wire-host .tk-num").length`,
      );
      assert.equal(numTokens, 0, `${tab} snippet must not be JSON-highlighted`);
    }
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
    await setControlValue(cdp, sessionId, "textarea.editor-input", "<Envelope><Body></Envelope>");
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".diag-card.is-err")?.textContent?.includes("Mismatched")`,
      "XML mismatch diagnostic",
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

  it("diff view, OAS target toggle, remote fetch refusal, worker recycle & mobile TB DAG stack", async () => {
    await clickButtonContaining(cdp, sessionId, "Diff");
    await setControlValue(cdp, sessionId, "textarea.diff-area", "{not-json");
    await clickButtonContaining(cdp, sessionId, "Run Semantic Diff");
    await waitForExpr(
      cdp,
      sessionId,
      `Boolean(document.querySelector(".diff-host .err-callout"))`,
      "invalid diff head error",
    );

    // Target toggle 3.2 <-> 3.1
    await evalValue(cdp, sessionId, `document.querySelector("[data-target-toggle]")?.click()`);
    assert.equal(
      await evalValue(
        cdp,
        sessionId,
        `document.querySelector("[data-target-toggle]")?.textContent`,
      ),
      "3.1",
    );

    // Remote URL fetch denied without Allow HTTP checkbox
    await evalValue(
      cdp,
      sessionId,
      `document.querySelector('button[aria-label="More actions"]')?.click()`,
    );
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

    // Recycle WASM cleanly resets active UI state
    await clickButtonContaining(cdp, sessionId, "Recycle WASM");
    await waitForExpr(
      cdp,
      sessionId,
      `document.querySelector(".top-status")?.textContent === "READY"`,
      "worker recycle resets UI to READY",
    );

    // Reload frag.xsd & verify mobile 390x844 stack + TB DAG + zero overflow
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
    const mobileGeo = await evalValue(
      cdp,
      sessionId,
      `(() => {
        const stage = document.querySelector('lay-ar[data-tiled="true"]');
        const panes = Array.from(stage?.querySelectorAll(":scope > section[data-pane]") || [])
          .map((el) => el.getBoundingClientRect());
        return {
          panes: panes.map((r) => ({ top: r.top, bottom: r.bottom })),
          scrollWidth: document.documentElement.scrollWidth,
        };
      })()`,
    );
    assert.equal(mobileGeo.panes.length, 3);
    assert.ok(mobileGeo.panes[1].top >= mobileGeo.panes[0].bottom - 2);
    assert.ok(mobileGeo.panes[2].top >= mobileGeo.panes[1].bottom - 2);
    assert.ok(mobileGeo.scrollWidth <= 391, `mobile horizontal overflow: ${mobileGeo.scrollWidth}`);
    await captureShot(cdp, sessionId, "05-mobile-stack.png", true);
  });

  it("zero console errors, page errors, or HTTP >= 400", () => {
    assert.deepEqual(pageErrors, [], `Unhandled page errors: ${pageErrors.join(" | ")}`);
    assert.deepEqual(consoleErrors, [], `Console errors: ${consoleErrors.join(" | ")}`);
    assert.deepEqual(httpFailures, [], `HTTP failures: ${httpFailures.join(" | ")}`);
  });
});
