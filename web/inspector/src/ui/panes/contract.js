// @ts-check

import { graph as createDavisGraph } from "lmnop/davis/vis/graph";
import { lmn } from "lmnop/lmn";
import { effect } from "lmnop/op/signal";
import { buildCodePre } from "../highlight.js";
import { icon } from "../icons.js";
import { store } from "../state.js";

/**
 * Normalize depgraph.Report from apic.wasm into davis/vis/graph nodes + edges.
 * @param {any} rawGraph
 * @param {string[]} missingList
 */
function toGraphInput(rawGraph, missingList) {
  const missingSet = new Set(missingList || []);
  /** @type {Map<string, { id: string, label: string, class: string, attrs: Record<string, string | boolean> }>} */
  const nodeMap = new Map();

  for (const rawNode of rawGraph?.nodes || []) {
    const id = String(typeof rawNode === "string" ? rawNode : rawNode?.id || rawNode?.name || "");
    if (!id) continue;
    const isMissing = Boolean(
      missingSet.has(id) ||
        (typeof rawNode === "object" && (rawNode?.missing || rawNode?.kind === "missing")),
    );
    const kind = String(
      (typeof rawNode === "object" && rawNode?.kind) || (isMissing ? "missing" : "affected"),
    );
    const label = id.split("/").pop() || id;
    nodeMap.set(id, {
      id,
      label,
      class: isMissing ? "is-missing" : "is-affected",
      attrs: { kind, fullPath: id, missing: isMissing },
    });
  }

  for (const m of missingList || []) {
    if (!nodeMap.has(m)) {
      nodeMap.set(m, {
        id: m,
        label: m.split("/").pop() || m,
        class: "is-missing",
        attrs: { kind: "missing", fullPath: m, missing: true },
      });
    }
  }

  /** @type {Array<{ id: string, from: string, to: string, arrow: "forward", class: string }>} */
  const edges = [];
  (rawGraph?.edges || []).forEach((/** @type {any} */ e, /** @type {number} */ idx) => {
    const from = String(e?.from || e?.source || "");
    const to = String(e?.to || e?.target || "");
    if (!from || !to) return;
    if (!nodeMap.has(from)) {
      nodeMap.set(from, {
        id: from,
        label: from.split("/").pop() || from,
        class: missingSet.has(from) ? "is-missing" : "is-affected",
        attrs: { kind: "node", fullPath: from, missing: missingSet.has(from) },
      });
    }
    if (!nodeMap.has(to)) {
      nodeMap.set(to, {
        id: to,
        label: to.split("/").pop() || to,
        class: missingSet.has(to) ? "is-missing" : "is-affected",
        attrs: { kind: "node", fullPath: to, missing: missingSet.has(to) },
      });
    }
    edges.push({ id: `e-${idx}`, from, to, arrow: "forward", class: "dag-edge" });
  });

  return { nodes: Array.from(nodeMap.values()), edges };
}

/**
 * @param {any} schema
 * @returns {HTMLElement}
 */
function renderSchemaTable(schema) {
  if (!schema) return lmn("p", { class: "muted" }, "No schema body.");
  const fields = Array.isArray(schema.fields) ? schema.fields : [];
  if (fields.length === 0) {
    const meta = [];
    if (schema.minimum) meta.push(`min: ${schema.minimum}`);
    if (schema.maximum) meta.push(`max: ${schema.maximum}`);
    if (schema.pattern) meta.push(`/${schema.pattern}/`);
    if (schema.enumValues?.length) meta.push(`enum: ${schema.enumValues.join(" | ")}`);
    return lmn("div", { class: "scalar-card" }, [
      lmn("span", { class: "badge b-schema" }, String(schema.kind || "schema").toUpperCase()),
      lmn("span", { class: "mono" }, schema.name || schema.kind || "scalar"),
      meta.length ? lmn("span", { class: "muted mono" }, meta.join(" · ")) : "",
    ]);
  }
  return lmn("div", { class: "schema-rows" }, [
    ...fields.map((/** @type {any} */ f) => {
      const notes = [];
      if (f.format) notes.push(f.format);
      if (f.minimum) notes.push(`>= ${f.minimum}`);
      if (f.maximum) notes.push(`<= ${f.maximum}`);
      if (f.enumValues?.length) notes.push(f.enumValues.join("|"));
      return lmn("div", { class: "schema-row" }, [
        lmn(
          "span",
          { class: f.required ? "flag is-req" : "flag is-opt" },
          f.required ? "req" : "opt",
        ),
        lmn("span", { class: "field-name mono" }, f.name),
        lmn("span", { class: "field-type mono" }, f.type),
        notes.length ? lmn("span", { class: "field-meta mono" }, notes.join(" · ")) : "",
      ]);
    }),
  ]);
}

/**
 * @param {{
 *   onLoadDemo: () => void,
 *   onOpenPicker: () => void,
 *   onMapAlias: (missingRef: string, targetKey: string) => void,
 *   onPasteInline: (missingRef: string, text: string) => void,
 *   onSkipPartial: (missingRef: string) => void,
 *   onRunDiff: () => void,
 *   onSwitchDetail: () => void,
 * }} actions
 */
export function mountContractPane(actions) {
  const titleEl = lmn("span", { class: "pane-title" }, "CONTRACT");
  const headActions = lmn("div", { class: "pane-head-actions" }, []);
  const bodyEl = lmn("div", { class: "pane-scroll contract-body" }, []);
  /** @type {ReturnType<typeof createDavisGraph> | null} */
  let activeGraphEl = null;

  function disposeGraph() {
    if (activeGraphEl) {
      activeGraphEl.dispose();
      activeGraphEl = null;
    }
  }

  const root = lmn("section", { class: "pane-shell contract-pane" }, [
    lmn("div", { class: "pane-head" }, [titleEl, headActions]),
    bodyEl,
  ]);

  function renderEmpty() {
    titleEl.textContent = "CONTRACT";
    headActions.replaceChildren();
    bodyEl.replaceChildren(
      lmn("div", { class: "empty-card" }, [
        lmn("h2", {}, "apic Inspector"),
        lmn(
          "p",
          { class: "muted" },
          "Zero-CDN OpenAPI 3.2.1, Swagger 2.0, WSDL 1.1, and XSD 1.0 workbench powered by apic.wasm + lmnop.",
        ),
        lmn("div", { class: "empty-actions" }, [
          lmn(
            "button",
            {
              type: "button",
              class: "primary-btn",
              do: ({ on }) => on("click", () => actions.onLoadDemo()),
            },
            [icon("bolt", 14), " Load Demo Spec"],
          ),
          lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn",
              do: ({ on }) => on("click", () => actions.onOpenPicker()),
            },
            [icon("upload", 14), " Open Files / .zip"],
          ),
        ]),
      ]),
    );
  }

  function renderDagView() {
    titleEl.textContent = "UNRESOLVED DEPENDENCIES";
    headActions.replaceChildren(
      store.summary
        ? lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn xs",
              do: ({ on }) => on("click", () => actions.onSwitchDetail()),
            },
            "Back to Contract",
          )
        : "",
    );

    const gInput = toGraphInput(store.graph, store.missing);
    const graphHost = lmn("div", { class: "dag-canvas" }, []);
    activeGraphEl = createDavisGraph(gInput, {
      direction: "LR",
      nodeWidth: 196,
      nodeHeight: 44,
      rankGap: 52,
      nodeGap: 18,
      ariaLabel: "Unresolved dependency graph",
      nodeTemplate: () =>
        lmn("div", { class: "dag-node" }, [
          lmn("span", { class: "dag-node-kind", "data-slot": "kind" }, ""),
          lmn("span", { class: "dag-node-label", "data-slot": "label" }, ""),
        ]),
      patchNode: (el, node) => {
        const isMiss = Boolean(node.attrs?.missing);
        el.classList.toggle("is-missing", isMiss);
        el.title = String(node.attrs?.fullPath || node.id);
        const kindEl = el.querySelector('[data-slot="kind"]');
        const labelEl = el.querySelector('[data-slot="label"]');
        if (kindEl)
          kindEl.textContent = isMiss
            ? "MISSING"
            : String(node.attrs?.kind || "AFFECTED").toUpperCase();
        if (labelEl) labelEl.textContent = node.label || node.id;
      },
    });
    graphHost.appendChild(activeGraphEl);

    const fileOptions = store.files.map((f) => f.path);
    const cards = store.missing.map((missRef) => {
      const suggestions = store.suggestions[missRef] || [];
      const selectEl = lmn(
        "select",
        { class: "field-input", "aria-label": `Alias target for ${missRef}` },
        [
          lmn("option", { value: "" }, "Select loaded file to map…"),
          ...fileOptions.map((fp) =>
            lmn(
              "option",
              { value: fp, selected: suggestions[0] === fp ? "selected" : undefined },
              suggestions.includes(fp) ? `${fp} (match)` : fp,
            ),
          ),
        ],
      );
      const pasteEl = lmn("textarea", {
        class: "field-input mono paste-area",
        rows: "3",
        placeholder: `Paste raw content for ${missRef}…`,
        "aria-label": `Inline content for ${missRef}`,
      });

      return lmn("div", { class: "recovery-card" }, [
        lmn("div", { class: "recovery-head" }, [
          lmn("span", { class: "badge b-delete" }, "MISSING"),
          lmn("span", { class: "mono recovery-ref" }, missRef),
        ]),
        lmn("div", { class: "recovery-row" }, [
          selectEl,
          lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn sm",
              do: ({ on }) =>
                on("click", () => {
                  if (selectEl.value) actions.onMapAlias(missRef, selectEl.value);
                }),
            },
            "Map Alias",
          ),
        ]),
        pasteEl,
        lmn("div", { class: "recovery-actions" }, [
          lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn sm",
              do: ({ on }) => on("click", () => actions.onOpenPicker()),
            },
            [icon("upload", 13), " Upload / .zip"],
          ),
          lmn(
            "button",
            {
              type: "button",
              class: "primary-btn sm",
              do: ({ on }) =>
                on("click", () => {
                  if (pasteEl.value.trim()) actions.onPasteInline(missRef, pasteEl.value);
                }),
            },
            "Save Paste & Reload",
          ),
          lmn(
            "button",
            {
              type: "button",
              class: "warn-btn sm",
              do: ({ on }) => on("click", () => actions.onSkipPartial(missRef)),
            },
            "Skip & Partial",
          ),
        ]),
      ]);
    });

    bodyEl.replaceChildren(
      store.error ? lmn("div", { class: "err-callout mono" }, store.error) : "",
      lmn(
        "div",
        { class: "section-label" },
        `FAILURE-ONLY DAG (${gInput.nodes.length} nodes · ${gInput.edges.length} edges)`,
      ),
      graphHost,
      lmn("div", { class: "section-label" }, "RECOVERY ACTIONS"),
      ...cards,
    );
  }

  function renderDiffView() {
    titleEl.textContent = "SEMANTIC DIFF";
    headActions.replaceChildren(
      lmn(
        "button",
        {
          type: "button",
          class: "ghost-btn xs",
          do: ({ on }) => on("click", () => actions.onSwitchDetail()),
        },
        "Back to Contract",
      ),
    );
    const headArea = lmn("textarea", {
      class: "field-input mono diff-area",
      rows: "9",
      placeholder: "Paste head OpenAPI/Swagger/WSDL/XSD spec to compare against the active spec…",
      "aria-label": "Head specification text for diff",
      value: store.diffHeadText,
      do: ({ el, on }) =>
        on("input", () => {
          store.diffHeadText = el.value;
        }),
    });

    const resultBox = store.diffError
      ? lmn("div", { class: "err-callout mono" }, store.diffError)
      : store.diffResult
        ? lmn("div", { class: "diff-result" }, [
            lmn(
              "span",
              { class: store.diffResult.has_breaking ? "badge b-delete" : "badge b-get" },
              store.diffResult.has_breaking ? "BREAKING CHANGES" : "NON-BREAKING",
            ),
            buildCodePre(JSON.stringify(store.diffResult, null, 2)),
          ])
        : lmn(
            "p",
            { class: "muted" },
            "Run OP_DIFF inside apic.wasm to inspect breaking vs. additive changes.",
          );

    bodyEl.replaceChildren(
      lmn("div", { class: "section-label" }, `BASE: ${store.entryPath || "active spec"}`),
      headArea,
      lmn(
        "button",
        {
          type: "button",
          class: "primary-btn sm",
          do: ({ on }) => on("click", () => actions.onRunDiff()),
        },
        [icon("diff", 14), " Run Semantic Diff"],
      ),
      resultBox,
    );
  }

  function renderDetail() {
    const detail = store.selectedDetail;
    if (!detail?.data) {
      if (store.missing.length > 0) {
        renderDagView();
        return;
      }
      renderEmpty();
      return;
    }

    if (detail.kind === "schema") {
      const s = detail.data;
      titleEl.textContent = "SCHEMA";
      headActions.replaceChildren();
      bodyEl.replaceChildren(
        lmn("div", { class: "contract-head" }, [
          lmn("span", { class: "badge b-schema" }, String(s.kind || "schema").toUpperCase()),
          lmn("strong", { class: "mono" }, s.name || "Schema"),
        ]),
        s.description ? lmn("p", { class: "muted" }, s.description) : "",
        renderSchemaTable(s),
        s.sampleText ? lmn("div", { class: "section-label" }, "SAMPLE PROJECTION") : "",
        s.sampleText ? buildCodePre(s.sampleText) : "",
      );
      return;
    }

    if (detail.kind === "endpoint" || detail.kind === "auth") {
      titleEl.textContent = detail.kind.toUpperCase();
      headActions.replaceChildren();
      bodyEl.replaceChildren(buildCodePre(JSON.stringify(detail.data, null, 2)));
      return;
    }

    const op = detail.data;
    titleEl.textContent = detail.kind === "webhook" ? "WEBHOOK CONTRACT" : "OPERATION CONTRACT";
    headActions.replaceChildren();

    const outcomes = (op.responses || []).map((/** @type {any} */ r) => {
      const isOpen = store.openOutcome === r.status;
      return lmn("div", { class: `outcome-card ${isOpen ? "is-open" : ""}` }, [
        lmn(
          "button",
          {
            type: "button",
            class: "outcome-toggle",
            "aria-expanded": String(isOpen),
            do: ({ on }) =>
              on("click", () => {
                store.openOutcome = isOpen ? "" : r.status;
              }),
          },
          [
            lmn(
              "span",
              {
                class: `badge ${r.status.startsWith("2") ? "b-get" : r.status.startsWith("4") ? "b-post" : "b-delete"}`,
              },
              `HTTP ${r.status}`,
            ),
            r.contentType ? lmn("span", { class: "mono ct-chip" }, r.contentType) : "",
            lmn("span", { class: "outcome-desc" }, r.description || "Response"),
          ],
        ),
        isOpen
          ? lmn("div", { class: "outcome-body" }, [
              renderSchemaTable(r.schema),
              r.sampleText
                ? lmn("div", { class: "section-label" }, "DETERMINISTIC SHAPE PROJECTION")
                : "",
              r.sampleText ? buildCodePre(r.sampleText, r.contentType) : "",
            ])
          : "",
      ]);
    });

    bodyEl.replaceChildren(
      lmn("div", { class: "contract-head" }, [
        lmn("span", { class: `badge b-${op.method}` }, op.method.toUpperCase()),
        lmn("span", { class: "mono op-path" }, op.path),
        lmn("span", { class: "op-id mono" }, op.id),
      ]),
      op.summary ? lmn("p", { class: "muted" }, op.summary) : "",
      op.requestSchema
        ? lmn(
            "div",
            { class: "section-label" },
            `REQUEST PAYLOAD (${op.requestContentType || "body"})`,
          )
        : "",
      op.requestSchema ? renderSchemaTable(op.requestSchema) : "",
      lmn("div", { class: "section-label" }, `EXCLUSIVE RESPONSE OUTCOMES (${outcomes.length})`),
      ...outcomes,
    );
  }

  const stop = effect(() => {
    disposeGraph();
    if (store.centerView === "diff") renderDiffView();
    else if (store.centerView === "dag" || store.status === "missing") renderDagView();
    else if (store.status === "empty") renderEmpty();
    else renderDetail();
  });

  return {
    el: root,
    dispose: () => {
      disposeGraph();
      stop();
    },
  };
}
