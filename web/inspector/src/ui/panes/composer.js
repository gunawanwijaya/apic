// @ts-check

import { lmn } from "lmnop/lmn";
import { effect } from "lmnop/op/signal";
import { buildCodePre, renderBackdrop } from "../highlight.js";
import { icon } from "../icons.js";
import { showToast, store } from "../state.js";

/**
 * @param {{
 *   onDraftChange: () => void,
 * }} actions
 */
export function mountComposerPane(actions) {
  const titleEl = lmn("span", { class: "pane-title" }, "COMPOSER");
  const headRight = lmn("div", { class: "pane-head-actions" }, []);
  const bodyEl = lmn("div", { class: "pane-scroll composer-body" }, []);
  /** @type {HTMLTextAreaElement | null} */
  let payloadTextarea = null;
  /** @type {HTMLElement | null} */
  let payloadBackdrop = null;
  /** @type {ResizeObserver | null} */
  let editorResizeObserver = null;
  /** @type {HTMLElement | null} */
  let diagContainer = null;
  /** @type {HTMLElement | null} */
  let wirePreHost = null;
  /** @type {HTMLElement | null} */
  let authErrEl = null;
  /** @type {HTMLInputElement | null} */
  let authInputEl = null;
  /** @type {Map<string, { input: HTMLInputElement, err: HTMLElement }>} */
  const paramEls = new Map();
  let mountedOpKey = "";

  function disposeEditorObserver() {
    if (editorResizeObserver) {
      editorResizeObserver.disconnect();
      editorResizeObserver = null;
    }
  }

  function syncEditorScroll() {
    if (payloadBackdrop && payloadTextarea) {
      payloadBackdrop.scrollTop = payloadTextarea.scrollTop;
      payloadBackdrop.scrollLeft = payloadTextarea.scrollLeft;
    }
  }

  const root = lmn("section", { class: "pane-shell composer-pane" }, [
    lmn("div", { class: "pane-head" }, [titleEl, headRight]),
    bodyEl,
  ]);

  function copySnippet() {
    const text = store.snippets[store.wireTab] || "";
    if (!text) return;
    navigator.clipboard
      ?.writeText(text)
      .then(() => showToast(`Copied ${store.wireTab.toUpperCase()} snippet`, "ok"))
      .catch(() => showToast("Clipboard blocked by browser", "err"));
  }

  /** @param {string} cmd */
  function copyCli(cmd) {
    navigator.clipboard
      ?.writeText(cmd)
      .then(() => showToast("Copied CLI command", "ok"))
      .catch(() => showToast("Clipboard blocked", "err"));
  }

  /** @param {any} op */
  function rebuildForOperation(op) {
    disposeEditorObserver();
    paramEls.clear();
    payloadTextarea = null;
    payloadBackdrop = null;
    authInputEl = null;
    authErrEl = null;

    titleEl.textContent = `${op.method.toUpperCase()} ${op.path}`;
    headRight.replaceChildren(
      lmn(
        "button",
        {
          type: "button",
          class: "primary-btn xs",
          do: ({ on }) => on("click", () => copySnippet()),
        },
        [icon("copy", 13), " Copy"],
      ),
    );

    const scheme = op.securitySchemes?.[0];
    const authSec = scheme
      ? (() => {
          const authWhere = scheme.in || scheme.scheme || scheme.type || "token";
          authInputEl = lmn("input", {
            type: "text",
            class: "field-input mono",
            placeholder: `${authWhere} credential…`,
            "aria-label": `Auth credential for ${scheme.name}`,
            value: store.authValue,
            do: ({ el, on }) =>
              on("input", () => {
                store.authValue = el.value;
                actions.onDraftChange();
              }),
          });
          authErrEl = lmn("div", { class: "inline-err", role: "alert" }, "");
          return lmn("div", { class: "comp-section" }, [
            lmn("div", { class: "section-label" }, `AUTH (${scheme.name} · ${authWhere})`),
            authInputEl,
            authErrEl,
          ]);
        })()
      : "";

    const paramNodes = (op.parameters || []).map((/** @type {any} */ p) => {
      const inp = lmn("input", {
        type: "text",
        class: "field-input mono",
        placeholder: p.defaultText || p.format || p.type || "value",
        "aria-label": `${p.in} parameter ${p.name}`,
        value: store.paramValues[p.name] || "",
        do: ({ el, on }) =>
          on("input", () => {
            store.paramValues = { ...store.paramValues, [p.name]: el.value };
            actions.onDraftChange();
          }),
      });
      const err = lmn("div", { class: "inline-err", role: "alert" }, "");
      paramEls.set(p.name, { input: inp, err });
      return lmn("div", { class: "param-row" }, [
        lmn("div", { class: "param-label" }, [
          lmn("span", { class: "flag is-opt" }, p.in),
          lmn("span", { class: "mono" }, p.name),
          p.required ? lmn("span", { class: "flag is-req" }, "req") : "",
        ]),
        inp,
        err,
      ]);
    });

    const payloadSec = op.requestSchema
      ? (() => {
          payloadBackdrop = lmn(
            "pre",
            { class: "editor-backdrop mono", "aria-hidden": "true" },
            "\n",
          );
          payloadTextarea = lmn("textarea", {
            class: "editor-input mono",
            spellcheck: "false",
            autocomplete: "off",
            autocapitalize: "off",
            "aria-label": `Request payload (${op.requestContentType || "json"})`,
            value: store.bodyText,
            do: ({ el, on }) => [
              on("input", () => {
                store.bodyText = el.value;
                syncEditorScroll();
                actions.onDraftChange();
              }),
              on("scroll", () => syncEditorScroll()),
            ],
          });
          if (typeof ResizeObserver === "function") {
            const ta = payloadTextarea;
            editorResizeObserver = new ResizeObserver(() => syncEditorScroll());
            editorResizeObserver.observe(ta);
          }
          return lmn("div", { class: "comp-section" }, [
            lmn(
              "div",
              { class: "section-label" },
              `PAYLOAD (${op.requestContentType || "application/json"})`,
            ),
            lmn("div", { class: "editor-stack" }, [payloadBackdrop, payloadTextarea]),
          ]);
        })()
      : "";

    diagContainer = lmn("div", { class: "diag-list" }, []);
    wirePreHost = lmn("div", { class: "wire-host" }, []);

    const wireTabs = lmn(
      "div",
      { class: "pill-row wire-tabs", role: "tablist", "aria-label": "Wire snippet format" },
      ["http", "curl", "fetch"].map((tab) =>
        lmn(
          "button",
          {
            type: "button",
            role: "tab",
            class: "pill-btn",
            "data-wire": tab,
            do: ({ on }) =>
              on("click", () => {
                store.wireTab = /** @type {any} */ (tab);
              }),
          },
          tab.toUpperCase(),
        ),
      ),
    );

    const cliBox = store.cli
      ? lmn("div", { class: "comp-section cli-box" }, [
          lmn("div", { class: "section-label" }, "EQUIVALENT APIC CLI"),
          lmn("div", { class: "cli-line" }, [
            lmn("code", { class: "mono" }, store.cli.convert),
            lmn(
              "button",
              {
                type: "button",
                class: "ghost-btn xs",
                "aria-label": "Copy apic convert command",
                do: ({ on }) => on("click", () => copyCli(store.cli?.convert || "")),
              },
              icon("copy", 12),
            ),
          ]),
          lmn("div", { class: "cli-line" }, [
            lmn("code", { class: "mono" }, store.cli.generate),
            lmn(
              "button",
              {
                type: "button",
                class: "ghost-btn xs",
                "aria-label": "Copy apic generate command",
                do: ({ on }) => on("click", () => copyCli(store.cli?.generate || "")),
              },
              icon("copy", 12),
            ),
          ]),
        ])
      : "";

    bodyEl.replaceChildren(
      authSec,
      paramNodes.length
        ? lmn("div", { class: "comp-section" }, [
            lmn("div", { class: "section-label" }, "PARAMETERS"),
            ...paramNodes,
          ])
        : "",
      payloadSec,
      diagContainer,
      lmn("div", { class: "comp-section" }, [wireTabs, wirePreHost]),
      cliBox,
    );
  }

  function syncDiagnostics() {
    const val = store.validation;
    const isFresh = store.evaluatedBodyText === store.bodyText;

    if (authInputEl && authErrEl) {
      const msg = val?.authIssue || "";
      authInputEl.setCustomValidity(msg);
      authInputEl.setAttribute("aria-invalid", msg ? "true" : "false");
      authErrEl.textContent = msg;
    }

    for (const [name, pair] of paramEls.entries()) {
      const msg = val?.paramIssues?.[name] || "";
      pair.input.setCustomValidity(msg);
      pair.input.setAttribute("aria-invalid", msg ? "true" : "false");
      pair.err.textContent = msg;
    }

    const op = store.selectedDetail?.data;
    const isXml = /\bxml\b/i.test(op?.requestContentType || "");
    if (payloadBackdrop) {
      const issues = isFresh ? val?.bodyIssues || [] : [];
      renderBackdrop(payloadBackdrop, store.bodyText, issues, isXml);
      syncEditorScroll();
    }
    if (payloadTextarea) {
      const hasErr = Boolean(isFresh && val?.bodyIssues?.some((i) => i.severity === "err"));
      payloadTextarea.setAttribute("aria-invalid", hasErr ? "true" : "false");
      const firstErr = isFresh ? val?.bodyIssues?.find((i) => i.severity === "err") : null;
      payloadTextarea.setCustomValidity(firstErr ? firstErr.msg : "");
    }

    if (diagContainer) {
      const items = isFresh ? val?.bodyIssues || [] : [];
      if (items.length === 0) {
        diagContainer.replaceChildren(
          val?.ok
            ? lmn("div", { class: "ok-pill" }, [icon("check", 13), " Request matches contract"])
            : "",
        );
      } else {
        diagContainer.replaceChildren(
          ...items.map((it) =>
            lmn(
              "button",
              {
                type: "button",
                class: `diag-card ${it.severity === "err" ? "is-err" : "is-warn"}`,
                do: ({ on }) =>
                  on("click", () => {
                    if (!payloadTextarea) return;
                    payloadTextarea.focus();
                    payloadTextarea.setSelectionRange(it.start, Math.max(it.start, it.end));
                  }),
              },
              [lmn("strong", { class: "mono" }, it.path), lmn("span", {}, it.msg)],
            ),
          ),
        );
      }
    }

    if (wirePreHost) {
      for (const btn of bodyEl.querySelectorAll("[data-wire]")) {
        const active = btn.getAttribute("data-wire") === store.wireTab;
        btn.classList.toggle("is-active", active);
        btn.setAttribute("aria-selected", String(active));
      }
      const txt = store.snippets[store.wireTab] || "";
      wirePreHost.replaceChildren(buildCodePre(txt, "plain"));
    }
  }

  const stop = effect(() => {
    const detail = store.selectedDetail;
    const isOp =
      detail && (detail.kind === "operation" || detail.kind === "webhook") && detail.data;
    if (!isOp) {
      disposeEditorObserver();
      mountedOpKey = "";
      titleEl.textContent = "COMPOSER";
      headRight.replaceChildren();
      bodyEl.replaceChildren(
        lmn(
          "p",
          { class: "empty-hint" },
          "Select an operation or webhook from Explorer to compose and validate requests.",
        ),
      );
      return;
    }
    const key = `${store.entryPath}:${detail.kind}:${detail.idx}`;
    if (key !== mountedOpKey) {
      mountedOpKey = key;
      rebuildForOperation(detail.data);
    }
    syncDiagnostics();
  });

  return {
    el: root,
    dispose: () => {
      disposeEditorObserver();
      stop();
    },
  };
}
