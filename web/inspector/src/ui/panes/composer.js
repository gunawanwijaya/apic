// @ts-check

import { lmn } from "lmnop/lmn";
import { effect } from "lmnop/op/signal";
import { buildCodePre, renderBackdrop } from "../highlight.js";
import { icon } from "../icons.js";
import { showToast, store } from "../state.js";

/** @param {string} raw */
function safeId(raw) {
  return String(raw || "field").replace(/[^a-zA-Z0-9_-]+/g, "_");
}

/** @param {boolean} required */
function reqDot(required) {
  return lmn(
    "span",
    {
      class: required ? "req-ico is-required" : "req-ico is-optional",
      title: required ? "Required" : "Optional",
      "aria-label": required ? "Required" : "Optional",
    },
    icon(required ? "asterisk" : "circle", required ? 11 : 10),
  );
}

/**
 * @param {{
 *   onDraftChange: () => void,
 *   onMobileContract: () => void,
 * }} actions
 */
export function mountComposerPane(actions) {
  const titleEl = lmn("span", { class: "pane-title" }, "COMPOSER");
  const headRight = lmn("div", { class: "pane-head-actions" }, []);
  const bodyEl = lmn("div", { class: "pane-scroll composer-body", tabindex: "-1" }, []);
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

  const mobileContractBtn = lmn(
    "button",
    {
      type: "button",
      class: "ghost-btn xs mobile-only",
      "data-mobile-nav": "contract",
      "aria-label": "Back to Contract",
      do: ({ on }) => on("click", () => actions.onMobileContract()),
    },
    [icon("arrowLeft", 13), " Contract"],
  );

  const root = lmn("section", { class: "pane-shell composer-pane" }, [
    lmn("div", { class: "pane-head" }, [
      lmn("div", { class: "pane-head-main" }, [mobileContractBtn, titleEl]),
      headRight,
    ]),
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

  /** @param {any} op */
  function rebuildForOperation(op) {
    disposeEditorObserver();
    paramEls.clear();
    payloadTextarea = null;
    payloadBackdrop = null;
    authInputEl = null;
    authErrEl = null;

    titleEl.textContent = "COMPOSER";
    headRight.replaceChildren();

    const servers = Array.isArray(op.servers) ? op.servers : [];
    const serverSec =
      servers.length > 1
        ? lmn("div", { class: "comp-section" }, [
            lmn("div", { class: "section-label" }, "SERVER"),
            lmn(
              "select",
              {
                id: "apic-server-select",
                name: "serverUrl",
                class: "field-input mono",
                "aria-label": "Target server URL",
                do: ({ el, on }) =>
                  on("change", () => {
                    store.selectedServerUrl = el.value;
                    actions.onDraftChange();
                  }),
              },
              servers.map((/** @type {any} */ s) =>
                lmn(
                  "option",
                  {
                    value: s.url,
                    selected:
                      (store.selectedServerUrl || op.serverUrl) === s.url ? "selected" : undefined,
                  },
                  s.summary ? `${s.url} (${s.summary})` : s.url,
                ),
              ),
            ),
          ])
        : "";

    const schemes = op.securitySchemes || [];
    const scheme =
      schemes.find((/** @type {any} */ s) => s.name === store.selectedAuthScheme) || schemes[0];
    const authSec = scheme
      ? (() => {
          /** @param {any} s */
          const schemeWhere = (s) =>
            s.type === "oauth2" || s.type === "openIdConnect"
              ? "bearer"
              : s.in || s.scheme || s.type || "token";
          const authWhere = schemeWhere(scheme);
          const authLabelText = lmn("span", {}, `AUTH (${scheme.name} · ${authWhere})`);
          const authLabel = lmn("div", { class: "section-label with-ico" }, [
            reqDot(Boolean(op.securityRequired)),
            authLabelText,
          ]);
          const schemeSelect =
            schemes.length > 1
              ? lmn(
                  "select",
                  {
                    id: "apic-auth-scheme",
                    name: "authScheme",
                    class: "field-input mono",
                    "aria-label": "Auth security scheme",
                    do: ({ el, on }) =>
                      on("change", () => {
                        store.selectedAuthScheme = el.value;
                        const next =
                          schemes.find((/** @type {any} */ s) => s.name === el.value) || schemes[0];
                        const nextWhere = schemeWhere(next);
                        authLabelText.textContent = `AUTH (${next.name} · ${nextWhere})`;
                        if (authInputEl) {
                          authInputEl.placeholder = `${nextWhere} credential…`;
                          authInputEl.setAttribute(
                            "aria-label",
                            `Auth credential for ${next.name}`,
                          );
                        }
                        actions.onDraftChange();
                      }),
                  },
                  schemes.map((/** @type {any} */ s) =>
                    lmn(
                      "option",
                      { value: s.name, selected: s.name === scheme.name ? "selected" : undefined },
                      `${s.name} (${schemeWhere(s)})`,
                    ),
                  ),
                )
              : "";
          authInputEl = lmn("input", {
            id: "apic-auth-cred",
            name: "authCredential",
            type: "text",
            autocomplete: "off",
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
          authErrEl = lmn("span", { class: "inline-err", role: "alert" }, "");
          return lmn("div", { class: "comp-section" }, [
            lmn("div", { class: "field-head" }, [authLabel, authErrEl]),
            schemeSelect,
            authInputEl,
          ]);
        })()
      : "";

    const paramNodes = (op.parameters || []).map(
      (/** @type {any} */ p, /** @type {number} */ idx) => {
        const pid = `apic-param-${idx}-${safeId(p.name)}`;
        const inp = lmn("input", {
          id: pid,
          name: `param_${safeId(p.in)}_${safeId(p.name)}`,
          type: "text",
          autocomplete: "off",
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
        const err = lmn("span", { class: "inline-err", role: "alert" }, "");
        paramEls.set(p.name, { input: inp, err });
        return lmn("div", { class: "param-row" }, [
          lmn("div", { class: "field-head" }, [
            lmn("label", { class: "param-label", for: pid }, [
              reqDot(Boolean(p.required)),
              lmn("span", { class: "flag is-opt" }, p.in),
              lmn("span", { class: "param-name mono" }, p.name),
            ]),
            err,
          ]),
          inp,
        ]);
      },
    );

    const reqMedia = Array.isArray(op.requestMedia) ? op.requestMedia : [];
    const activeCt = store.selectedContentType || op.requestContentType || "application/json";
    const payloadSec = op.requestSchema
      ? (() => {
          payloadBackdrop = lmn(
            "pre",
            { class: "editor-backdrop mono", "aria-hidden": "true" },
            "\n",
          );
          payloadTextarea = lmn("textarea", {
            id: "apic-payload-body",
            name: "payloadBody",
            class: "editor-input mono",
            spellcheck: "false",
            autocomplete: "off",
            autocapitalize: "off",
            "aria-label": `Request payload (${activeCt})`,
            do: ({ el, on }) => {
              el.value = store.bodyText;
              return [
                on("input", () => {
                  store.bodyText = el.value;
                  syncEditorScroll();
                  actions.onDraftChange();
                }),
                on("scroll", () => syncEditorScroll()),
              ];
            },
          });
          if (typeof ResizeObserver === "function") {
            const ta = payloadTextarea;
            editorResizeObserver = new ResizeObserver(() => syncEditorScroll());
            editorResizeObserver.observe(ta);
          }

          const ctLabel = lmn(
            "div",
            { class: "section-label" },
            reqMedia.length > 1 ? "PAYLOAD" : `PAYLOAD (${activeCt})`,
          );
          const ctTabs =
            reqMedia.length > 1
              ? lmn(
                  "div",
                  {
                    class: "pill-row media-tabs",
                    role: "tablist",
                    "aria-label": "Request Content-Type",
                  },
                  reqMedia.map((/** @type {any} */ m) =>
                    lmn(
                      "button",
                      {
                        type: "button",
                        role: "tab",
                        class: `pill-btn mono${m.contentType === activeCt ? " is-active" : ""}`,
                        "aria-selected": String(m.contentType === activeCt),
                        "data-media-ct": m.contentType,
                        do: ({ on }) =>
                          on("click", () => {
                            const nextCt = m.contentType;
                            if (store.selectedContentType === nextCt) return;
                            store.selectedContentType = nextCt;
                            for (const btn of typeof ctTabs === "string"
                              ? []
                              : Array.from(ctTabs.querySelectorAll("[data-media-ct]"))) {
                              const act = btn.getAttribute("data-media-ct") === nextCt;
                              btn.classList.toggle("is-active", act);
                              btn.setAttribute("aria-selected", String(act));
                            }
                            if (payloadTextarea) {
                              store.bodyText = m.sampleText || "";
                              payloadTextarea.value = store.bodyText;
                              payloadTextarea.setAttribute(
                                "aria-label",
                                `Request payload (${nextCt})`,
                              );
                            }
                            actions.onDraftChange();
                          }),
                      },
                      m.contentType,
                    ),
                  ),
                )
              : "";

          return lmn("div", { class: "comp-section" }, [
            lmn("div", { class: "section-heading" }, [ctLabel, ctTabs]),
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

    const copyBtn = lmn(
      "button",
      {
        type: "button",
        class: "primary-btn xs",
        do: ({ on }) => on("click", () => copySnippet()),
      },
      [icon("copy", 13), " Copy"],
    );

    bodyEl.replaceChildren(
      serverSec,
      authSec,
      paramNodes.length
        ? lmn("div", { class: "comp-section" }, [
            lmn("div", { class: "section-label" }, "PARAMETERS"),
            ...paramNodes,
          ])
        : "",
      payloadSec,
      diagContainer,
      lmn("div", { class: "comp-section" }, [
        lmn("div", { class: "wire-bar" }, [wireTabs, copyBtn]),
        wirePreHost,
      ]),
    );
  }

  function syncDiagnostics() {
    const val = store.validation;
    const isFresh = store.evaluatedBodyText === store.bodyText;

    if (authInputEl && authErrEl) {
      const msg = val?.authIssue || "";
      authInputEl.setCustomValidity(msg);
      authInputEl.setAttribute("aria-invalid", msg ? "true" : "false");
      authInputEl.title = msg;
      authErrEl.textContent = msg;
      authErrEl.title = msg;
    }

    for (const [name, pair] of paramEls.entries()) {
      const msg = val?.paramIssues?.[name] || "";
      pair.input.setCustomValidity(msg);
      pair.input.setAttribute("aria-invalid", msg ? "true" : "false");
      pair.input.title = msg;
      pair.err.textContent = msg;
      pair.err.title = msg;
    }

    const op = store.selectedDetail?.data;
    const activeCt = store.selectedContentType || op?.requestContentType || "";
    const isXml = /\bxml\b/i.test(activeCt);
    if (payloadBackdrop) {
      const issues = isFresh ? val?.bodyIssues || [] : [];
      renderBackdrop(payloadBackdrop, store.bodyText, issues, isXml);
      syncEditorScroll();
    }
    if (payloadTextarea) {
      if (payloadTextarea.value !== store.bodyText && document.activeElement !== payloadTextarea) {
        payloadTextarea.value = store.bodyText;
      }
      const hasErr = Boolean(isFresh && val?.bodyIssues?.some((i) => i.severity === "err"));
      payloadTextarea.setAttribute("aria-invalid", hasErr ? "true" : "false");
      const firstErr = isFresh ? val?.bodyIssues?.find((i) => i.severity === "err") : null;
      payloadTextarea.setCustomValidity(firstErr ? firstErr.msg : "");
    }

    if (diagContainer) {
      /** @param {number} offset */
      const scrollTextareaToOffset = (offset) => {
        if (!payloadTextarea || !payloadBackdrop) return;
        const walker = document.createTreeWalker(payloadBackdrop, NodeFilter.SHOW_TEXT);
        let pos = 0;
        /** @type {Node | null} */
        let targetNode = null;
        /** @type {Node | null} */
        let lastNode = null;
        let localOffset = 0;
        for (let node = walker.nextNode(); node; node = walker.nextNode()) {
          const len = node.nodeValue?.length ?? 0;
          lastNode = node;
          if (pos + len > offset) {
            targetNode = node;
            localOffset = Math.max(0, offset - pos);
            break;
          }
          pos += len;
        }
        if (!targetNode && lastNode) {
          targetNode = lastNode;
          localOffset = lastNode.nodeValue?.length ?? 0;
        }
        let relTop = -1;
        if (targetNode) {
          const len = targetNode.nodeValue?.length ?? 0;
          const range = document.createRange();
          range.setStart(targetNode, localOffset);
          range.setEnd(targetNode, Math.min(localOffset + 1, len));
          const rect = range.getClientRects()[0] || range.getBoundingClientRect();
          if (rect.height > 0) {
            relTop =
              rect.top - payloadBackdrop.getBoundingClientRect().top + payloadBackdrop.scrollTop;
          }
        }
        if (relTop < 0) {
          const lh = Number.parseFloat(getComputedStyle(payloadTextarea).lineHeight) || 22;
          relTop = (store.bodyText.slice(0, offset).split("\n").length - 1) * lh;
        }
        payloadTextarea.scrollTop = Math.max(0, relTop - payloadTextarea.clientHeight * 0.35);
        syncEditorScroll();
      };

      const items = isFresh ? val?.bodyIssues || [] : [];
      if (items.length === 0) {
        diagContainer.replaceChildren(
          val?.ok
            ? lmn("div", { class: "ok-pill" }, [icon("check", 14), " Request matches contract"])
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
                    const end = Math.max(it.start, it.end);
                    payloadTextarea.focus({ preventScroll: true });
                    payloadTextarea.setSelectionRange(it.start, end);
                    scrollTextareaToOffset(it.start);
                    payloadTextarea.scrollIntoView({ block: "nearest" });
                  }),
              },
              [
                lmn("span", { class: "diag-head" }, [
                  icon(it.severity === "err" ? "circleX" : "alert", 13),
                  lmn("strong", { class: "mono" }, it.path),
                ]),
                lmn("span", {}, it.msg),
              ],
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
      const mode =
        store.wireTab === "http"
          ? "http"
          : store.wireTab === "curl"
            ? "curl"
            : store.wireTab === "fetch"
              ? "js"
              : "plain";
      wirePreHost.replaceChildren(buildCodePre(txt, mode));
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
