// @ts-check

import { lmn } from "lmnop/lmn";
import { effect } from "lmnop/op/signal";
import { icon } from "../icons.js";
import { store } from "../state.js";

const GROUPS = [
  ["all", "All"],
  ["operations", "Ops"],
  ["webhooks", "Hooks"],
  ["schemas", "Schemas"],
  ["auth", "Auth"],
  ["endpoints", "Servers"],
];

/**
 * @param {{
 *   onQuery: () => void,
 *   onLoadMore: () => void,
 *   onSelectRow: (row: { key: string, refKind: string, refIdx: number }) => void,
 *   onOpenDag: () => void,
 *   onOpenDiff: () => void,
 * }} actions
 */
export function mountExplorerPane(actions) {
  const searchInput = lmn("input", {
    type: "search",
    class: "field-input search-input",
    placeholder: "Filter endpoints, ops, schemas…",
    "aria-label": "Filter specification items",
    do: ({ el, on }) =>
      on("input", () => {
        store.explorerQuery = el.value;
        actions.onQuery();
      }),
  });

  const groupRow = lmn(
    "div",
    { class: "pill-row", role: "tablist", "aria-label": "Explorer categories" },
    GROUPS.map(([id, label]) =>
      lmn(
        "button",
        {
          type: "button",
          role: "tab",
          class: "pill-btn",
          "data-group": id,
          do: ({ on }) =>
            on("click", () => {
              store.explorerGroup = /** @type {any} */ (id);
              actions.onQuery();
            }),
        },
        label,
      ),
    ),
  );

  const metaLine = lmn("div", { class: "explorer-meta" }, "");
  const alertBar = lmn("div", { class: "explorer-alerts" }, []);
  const listEl = lmn(
    "div",
    { class: "explorer-list", role: "listbox", "aria-label": "API entries" },
    [],
  );
  const footerBar = lmn("div", { class: "explorer-footer", hidden: "hidden" }, []);

  const root = lmn("section", { class: "pane-shell explorer-pane" }, [
    lmn("div", { class: "pane-head" }, [
      lmn("span", { class: "pane-title" }, "EXPLORER"),
      lmn("div", { class: "pane-head-actions" }, [
        lmn(
          "button",
          {
            type: "button",
            class: "ghost-btn xs",
            title: "Compare normalized spec against another version (OP_DIFF)",
            do: ({ on }) => on("click", () => actions.onOpenDiff()),
          },
          [icon("diff", 13), " Diff"],
        ),
      ]),
    ]),
    lmn("div", { class: "explorer-controls" }, [
      lmn("div", { class: "search-wrap" }, [icon("search", 14), searchInput]),
      groupRow,
      metaLine,
      alertBar,
    ]),
    listEl,
    footerBar,
  ]);

  const stop = effect(() => {
    const g = store.explorerGroup;
    for (const btn of groupRow.querySelectorAll("button")) {
      const active = btn.dataset.group === g;
      btn.classList.toggle("is-active", active);
      btn.setAttribute("aria-selected", String(active));
    }

    const shownCount = store.explorerRows.length;
    if (store.summary) {
      const c = store.summary.counts;
      const countText =
        shownCount < store.explorerTotal
          ? `${shownCount} of ${store.explorerTotal} shown`
          : `${store.explorerTotal} shown`;
      metaLine.textContent = `${c.operations} ops · ${c.webhooks} hooks · ${c.schemas} schemas · ${c.auth} auth (${countText})`;
    } else {
      metaLine.textContent =
        store.files.length > 0
          ? `${store.files.length} ${store.files.length === 1 ? "file" : "files"} loaded in workspace`
          : "No spec loaded";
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
            icon("alert", 14),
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

    if (rows.length === 0) {
      const msg =
        store.status === "missing"
          ? "Strict compilation blocked by unresolved refs. Resolve them in the middle pane or click Skip & Partial."
          : store.summary
            ? "No matching entries."
            : "Drop OpenAPI, Swagger, WSDL, XSD, or a .zip archive — or load the built-in demo.";
      listEl.replaceChildren(lmn("p", { class: "empty-hint" }, msg));
      return;
    }

    lmn.list(
      listEl,
      rows,
      (r) => r.key,
      (r) =>
        lmn(
          "button",
          {
            type: "button",
            role: "option",
            class: "exp-row",
            "data-key": r.key,
            do: ({ on }) => on("click", () => actions.onSelectRow(r)),
          },
          [
            lmn("span", { class: `badge b-${r.badge.toLowerCase()}` }, r.badge.toUpperCase()),
            lmn("span", { class: "exp-text" }, [
              lmn("span", { class: "exp-label" }, r.label),
              r.sub ? lmn("span", { class: "exp-sub" }, r.sub) : "",
            ]),
          ],
        ),
      (el, r) => {
        const selected = r.key === activeKey && store.centerView === "detail";
        el.classList.toggle("is-selected", selected);
        el.setAttribute("aria-selected", String(selected));
      },
    );
  });

  return { el: root, dispose: stop };
}
