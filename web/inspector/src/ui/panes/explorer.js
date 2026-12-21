// @ts-check

import { lmn } from "lmnop/lmn";
import { effect } from "lmnop/op/signal";
import { icon } from "../icons.js";
import { stripInlineMd } from "../markdown.js";
import { store } from "../state.js";

/** @type {Array<[string, string, string]>} */
const GROUPS = [
  ["all", "ALL", "layers"],
  ["operations", "OPERATIONS", "arrows"],
  ["webhooks", "WEBHOOKS", "webhook"],
  ["schemas", "SCHEMAS", "braces"],
  ["auth", "SECURITY", "lock"],
  ["endpoints", "SERVERS", "server"],
];

const METHOD_BADGES = new Set(["get", "post", "put", "patch", "delete"]);

/** @param {string} kind */
function schemaBadgeVisual(kind) {
  const k = String(kind || "").toLowerCase();
  if (k === "union") return { ico: "union", tint: "b-ico-union" };
  if (k === "enum") return { ico: "list", tint: "b-ico-enum" };
  if (k === "array") return { ico: "brackets", tint: "b-ico-array" };
  if (k === "struct") return { ico: "braces", tint: "b-ico-struct" };
  return { ico: "", tint: "" };
}

/**
 * Render Explorer row badge: CVD color-coded verbs for operations;
 * monochrome SVG-paired classifier badges (with subtle icon-only schema kind tints) for structured types;
 * icon-free neutral badges for primitive schemas.
 * @param {{ refKind: string, badge: string }} r
 */
function renderRowBadge(r) {
  if (r.refKind === "endpoint") {
    return lmn("span", { class: "badge b-classifier" }, [icon("server", 12), "SERVER"]);
  }
  if (r.refKind === "webhook") {
    return lmn("span", { class: "badge b-classifier" }, [icon("webhook", 12), "WEBHOOK"]);
  }
  if (r.refKind === "schema") {
    const vis = schemaBadgeVisual(r.badge);
    const cls = vis.tint ? `badge b-classifier ${vis.tint}` : "badge b-classifier";
    return lmn(
      "span",
      { class: cls },
      vis.ico ? [icon(vis.ico, 12), r.badge.toUpperCase()] : r.badge.toUpperCase(),
    );
  }
  if (r.refKind === "auth") {
    return lmn("span", { class: "badge b-classifier" }, [icon("lock", 12), "SECURITY"]);
  }
  const low = r.badge.toLowerCase();
  const cls = METHOD_BADGES.has(low) ? `b-${low}` : "b-custom";
  return lmn("span", { class: `badge ${cls}` }, r.badge.toUpperCase());
}

/**
 * @param {{
 *   onQuery: () => void,
 *   onLoadMore: () => void,
 *   onSelectRow: (row: { key: string, refKind: string, refIdx: number }) => void,
 *   onOpenDag: () => void,
 *   onFocusSearch: () => void,
 * }} actions
 */
export function mountExplorerPane(actions) {
  const isMac = /Mac|iPhone|iPad/i.test(navigator.userAgent || "");
  const shortcutLabel = isMac ? "⌘K" : "Ctrl K";
  const searchKbd = lmn("kbd", { class: "search-kbd mono", "aria-hidden": "true" }, shortcutLabel);

  const listEl = lmn(
    "div",
    { class: "explorer-list", role: "listbox", "aria-label": "API entries" },
    [],
  );

  const searchInput = lmn("input", {
    id: "apic-explorer-search",
    name: "explorerQuery",
    type: "search",
    autocomplete: "off",
    class: "field-input search-input",
    placeholder: "Filter operations, schemas, servers…",
    "aria-label": "Filter specification items",
    do: ({ el, on }) => [
      on("focus", () => {
        searchKbd.textContent = "Esc";
        searchKbd.classList.add("is-esc");
      }),
      on("blur", () => {
        searchKbd.textContent = shortcutLabel;
        searchKbd.classList.remove("is-esc");
      }),
      on("input", () => {
        store.explorerQuery = el.value;
        actions.onQuery();
      }),
      on("keydown", (ev) => {
        if (ev.key === "ArrowDown" || ev.key === "Enter") {
          const target = /** @type {HTMLButtonElement | null} */ (
            listEl.querySelector(".exp-row.is-selected") || listEl.querySelector(".exp-row")
          );
          if (target) {
            ev.preventDefault();
            ev.stopPropagation();
            target.focus();
            target.scrollIntoView({ block: "nearest" });
          }
          return;
        }
        if (ev.key !== "Escape" || store.moreOpen) return;
        ev.preventDefault();
        ev.stopPropagation();
        if (el.value) {
          el.value = "";
          store.explorerQuery = "";
          actions.onQuery();
        } else {
          el.blur();
        }
      }),
    ],
  });

  /** @param {KeyboardEvent} ev */
  const onGlobalKeydown = (ev) => {
    if ((ev.ctrlKey || ev.metaKey) && !ev.altKey && ev.key.toLowerCase() === "k") {
      ev.preventDefault();
      if (store.moreOpen) store.moreOpen = false;
      actions.onFocusSearch();
      searchInput.focus();
      searchInput.select();
    }
  };
  window.addEventListener("keydown", onGlobalKeydown);

  /** @type {Map<string, HTMLElement>} */
  const countEls = new Map();
  const groupRow = lmn(
    "div",
    { class: "pill-row classifier-row", role: "tablist", "aria-label": "Explorer categories" },
    GROUPS.map(([id, label, ico]) => {
      const cnt = lmn("span", { class: "pill-count mono" }, "0");
      countEls.set(id, cnt);
      return lmn(
        "button",
        {
          type: "button",
          role: "tab",
          class: "pill-btn classifier-pill",
          "data-group": id,
          do: ({ on }) =>
            on("click", () => {
              store.explorerGroup = /** @type {any} */ (id);
              actions.onQuery();
            }),
        },
        [icon(ico, 13), label, cnt],
      );
    }),
  );

  const metaLine = lmn("div", { class: "explorer-meta", hidden: "hidden" }, "");
  const alertBar = lmn("div", { class: "explorer-alerts" }, []);
  const emptyHintEl = lmn("p", { class: "empty-hint", hidden: "hidden" }, "");
  const footerBar = lmn("div", { class: "explorer-footer", hidden: "hidden" }, []);

  const root = lmn("section", { class: "pane-shell explorer-pane" }, [
    lmn("div", { class: "pane-head" }, [lmn("span", { class: "pane-title" }, "EXPLORER")]),
    lmn("div", { class: "explorer-controls" }, [
      lmn("div", { class: "search-wrap" }, [icon("search", 14), searchInput, searchKbd]),
      groupRow,
      metaLine,
      alertBar,
    ]),
    emptyHintEl,
    listEl,
    footerBar,
  ]);

  const stop = effect(() => {
    const c = store.summary?.counts;
    const totalAll = c ? c.endpoints + c.operations + c.webhooks + c.schemas + c.auth : 0;
    /** @type {Record<string, number>} */
    const counts = {
      all: totalAll,
      operations: c?.operations || 0,
      webhooks: c?.webhooks || 0,
      schemas: c?.schemas || 0,
      auth: c?.auth || 0,
      endpoints: c?.endpoints || 0,
    };

    const g = store.explorerGroup;
    if (store.summary && g !== "all" && (counts[g] ?? 0) === 0) {
      queueMicrotask(() => {
        if (store.explorerGroup === g) {
          store.explorerGroup = "all";
          actions.onQuery();
        }
      });
    }

    for (const btn of groupRow.querySelectorAll("button")) {
      const id = btn.dataset.group || "all";
      const count = counts[id] ?? 0;
      const isDisabled = id !== "all" && count === 0;
      btn.disabled = isDisabled;
      const active = id === g && !isDisabled;
      btn.classList.toggle("is-active", active);
      btn.setAttribute("aria-selected", String(active));
    }

    for (const [id, el] of countEls.entries()) {
      el.textContent = String(counts[id] ?? 0);
    }

    const shownCount = store.explorerRows.length;
    if (store.summary) {
      if (shownCount < store.explorerTotal) {
        metaLine.textContent = `${shownCount} of ${store.explorerTotal} shown`;
        metaLine.hidden = false;
      } else if (store.explorerQuery.trim()) {
        metaLine.textContent = `${store.explorerTotal} matching`;
        metaLine.hidden = false;
      } else {
        metaLine.textContent = "";
        metaLine.hidden = true;
      }
    } else {
      metaLine.textContent =
        store.files.length > 0
          ? `${store.files.length} ${store.files.length === 1 ? "file" : "files"} loaded in workspace`
          : "No spec loaded";
      metaLine.hidden = false;
    }

    if (store.missing.length > 0) {
      alertBar.replaceChildren(
        lmn(
          "button",
          {
            type: "button",
            class: store.status === "missing" ? "dag-banner is-err" : "dag-banner is-warn",
            do: ({ on }) => on("click", () => actions.onOpenDag()),
          },
          [
            icon(store.status === "missing" ? "circleX" : "alert", 14),
            lmn(
              "span",
              {},
              store.status === "missing"
                ? `Missing ${store.missing.length} ref(s) — Open Resolver DAG`
                : `PARTIAL · ${store.missing.length} missing ref(s) — Heal DAG`,
            ),
          ],
        ),
      );
    } else {
      alertBar.replaceChildren();
    }

    const activeKey = store.selectedKey;
    const isDetailView = store.centerView === "detail";
    const rows = store.explorerRows;
    const remaining = Math.max(0, store.explorerTotal - rows.length);
    footerBar.hidden = remaining === 0;
    if (remaining > 0) {
      footerBar.replaceChildren(
        lmn(
          "button",
          {
            type: "button",
            class: "ghost-btn sm",
            do: ({ on }) => on("click", () => actions.onLoadMore()),
          },
          `Load more (${remaining} remaining)`,
        ),
      );
    } else {
      footerBar.replaceChildren();
    }

    const rowScope = store.entryPath;
    lmn.list(
      listEl,
      rows,
      (r) => `${rowScope}|${r.key}|${r.refKind}|${r.badge}|${r.label}|${r.sub}`,
      (r) => {
        const cleanSub = stripInlineMd(r.sub || "");
        return lmn(
          "button",
          {
            type: "button",
            role: "option",
            class: "exp-row",
            "data-key": r.key,
            title: cleanSub ? `${r.label} — ${cleanSub}` : r.label,
            do: ({ on }) => on("click", () => actions.onSelectRow(r)),
          },
          [
            renderRowBadge(r),
            lmn("span", { class: "exp-text" }, [
              lmn("span", { class: "exp-label" }, r.label),
              cleanSub ? lmn("span", { class: "exp-sub" }, cleanSub) : "",
            ]),
          ],
        );
      },
    );

    for (let i = 0; i < listEl.children.length; i += 1) {
      const el = /** @type {HTMLElement} */ (listEl.children[i]);
      const selected = isDetailView && el.dataset.key === activeKey;
      el.classList.toggle("is-selected", selected);
      el.setAttribute("aria-selected", String(selected));
    }

    if (rows.length === 0) {
      emptyHintEl.textContent =
        store.status === "missing"
          ? "Strict compilation blocked by unresolved refs. Resolve them in the middle pane or click Skip & Partial."
          : store.summary
            ? "No matching entries."
            : "Drop OpenAPI, Swagger, WSDL, XSD, or a .zip archive — or load the built-in demo.";
      emptyHintEl.hidden = false;
      listEl.hidden = true;
    } else {
      emptyHintEl.hidden = true;
      listEl.hidden = false;
    }
  });

  return {
    el: root,
    dispose: () => {
      window.removeEventListener("keydown", onGlobalKeydown);
      stop();
    },
  };
}
