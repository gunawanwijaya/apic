// @ts-check

import { graph as createDavisGraph } from "lmnop/davis/vis/graph";
import { lmn } from "lmnop/lmn";
import { effect } from "lmnop/op/signal";
import { buildCodePre } from "../highlight.js";
import { icon } from "../icons.js";
import { store } from "../state.js";

/** @param {string} id */
function stripNodePrefix(id) {
  return id.replace(/^(?:ref|schema|op|webhook|path):/, "");
}

/**
 * Normalize depgraph.Report from apic.wasm into davis/vis/graph nodes + edges.
 * Matches depgraph.RefID("ref:<path>") against bare entries in graph.missing
 * so missing nodes are highlighted in-place instead of duplicating as orphans.
 * @param {any} rawGraph
 * @param {string[]} missingList
 */
function toGraphInput(rawGraph, missingList) {
  const missingSet = new Set(missingList || []);
  /** @param {string} id */
  const isRefMissing = (id) => missingSet.has(id) || missingSet.has(stripNodePrefix(id));

  /** @type {Map<string, { id: string, label: string, class: string, attrs: Record<string, string | boolean> }>} */
  const nodeMap = new Map();
  /** @type {Set<string>} */
  const coveredMissing = new Set();

  for (const rawNode of rawGraph?.nodes || []) {
    const id = String(typeof rawNode === "string" ? rawNode : rawNode?.id || rawNode?.name || "");
    if (!id) continue;
    const bare = stripNodePrefix(id);
    const isMissing = Boolean(
      isRefMissing(id) ||
        (typeof rawNode === "object" && (rawNode?.missing || rawNode?.kind === "missing")),
    );
    if (isMissing) {
      coveredMissing.add(id);
      coveredMissing.add(bare);
    }
    const kind = String(
      (typeof rawNode === "object" && rawNode?.kind) || (isMissing ? "missing" : "affected"),
    );
    const label = bare.split("/").pop() || bare;
    nodeMap.set(id, {
      id,
      label,
      class: isMissing ? "is-missing" : "is-affected",
      attrs: { kind, fullPath: bare, missing: isMissing },
    });
  }

  for (const m of missingList || []) {
    if (coveredMissing.has(m) || nodeMap.has(m) || nodeMap.has(`ref:${m}`)) continue;
    const label = m.split("/").pop() || m;
    nodeMap.set(m, {
      id: m,
      label,
      class: "is-missing",
      attrs: { kind: "missing", fullPath: m, missing: true },
    });
  }

  /** @type {Array<{ id: string, from: string, to: string, arrow: "forward", class: string }>} */
  const edges = [];
  (rawGraph?.edges || []).forEach((/** @type {any} */ e, /** @type {number} */ idx) => {
    const from = String(e?.from || e?.source || "");
    const to = String(e?.to || e?.target || "");
    if (!from || !to) return;
    for (const endId of [from, to]) {
      if (!nodeMap.has(endId)) {
        const bare = stripNodePrefix(endId);
        const miss = isRefMissing(endId);
        nodeMap.set(endId, {
          id: endId,
          label: bare.split("/").pop() || bare,
          class: miss ? "is-missing" : "is-affected",
          attrs: { kind: miss ? "missing" : "node", fullPath: bare, missing: miss },
        });
      }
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
  /** @type {ResizeObserver | null} */
  let dagResizeObserver = null;
  let dagDir = /** @type {"LR" | "TB"} */ ("LR");
  /** @type {HTMLElement | null} */
  let dagGraphHost = null;
  let dagGraphSig = "";
  let dagMissingSig = "";
  /** @type {Map<string, HTMLSelectElement>} */
  const dagSelects = new Map();
  /** @type {Map<string, { alias: string, paste: string }>} */
  const recoveryDrafts = new Map();

  let mountedMode = "";
  let mountedDetailKey = "";
  /** @type {Map<string, { card: HTMLElement, btn: HTMLButtonElement, body: HTMLElement, rendered: boolean, data: any }>} */
  const outcomeEntries = new Map();
  /** @type {HTMLElement | null} */
  let diffResultHost = null;
  let diffMountedBase = "";

  function disposeGraph() {
    if (dagResizeObserver) {
      dagResizeObserver.disconnect();
      dagResizeObserver = null;
    }
    if (activeGraphEl) {
      activeGraphEl.dispose();
      activeGraphEl = null;
    }
  }

  /**
   * @param {HTMLElement} host
   * @param {ReturnType<typeof toGraphInput>} gInput
   * @param {"LR" | "TB"} direction
   */
  function mountGraphInstance(host, gInput, direction) {
    if (activeGraphEl) {
      activeGraphEl.dispose();
      activeGraphEl = null;
    }
    dagDir = direction;
    const availW = host.clientWidth || bodyEl.clientWidth || window.innerWidth;
    const nodeWidth =
      direction === "TB" ? Math.max(150, Math.min(240, Math.floor(availW - 44))) : 196;
    activeGraphEl = createDavisGraph(gInput, {
      direction,
      nodeWidth,
      nodeHeight: 44,
      rankGap: direction === "TB" ? 36 : 52,
      nodeGap: 16,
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
        if (kindEl) {
          kindEl.textContent = isMiss
            ? "MISSING"
            : String(node.attrs?.kind || "AFFECTED").toUpperCase();
        }
        if (labelEl) labelEl.textContent = node.label || node.id;
      },
    });
    host.replaceChildren(activeGraphEl);
    requestAnimationFrame(() => {
      activeGraphEl?.fit();
    });
  }

  /** @param {string[]} fileOptions */
  function syncSelectOptions(fileOptions) {
    for (const [missRef, selectEl] of dagSelects.entries()) {
      const draft = recoveryDrafts.get(missRef);
      const suggestions = store.suggestions[missRef] || [];
      const chosen =
        draft?.alias && fileOptions.includes(draft.alias)
          ? draft.alias
          : suggestions[0] && fileOptions.includes(suggestions[0])
            ? suggestions[0]
            : "";
      const opts = [
        lmn("option", { value: "" }, "Select loaded file to map…"),
        ...fileOptions.map((fp) =>
          lmn(
            "option",
            { value: fp, selected: chosen === fp ? "selected" : undefined },
            suggestions.includes(fp) ? `${fp} (match)` : fp,
          ),
        ),
      ];
      selectEl.replaceChildren(...opts);
      selectEl.value = chosen;
    }
  }

  function syncOutcomes() {
    for (const [status, entry] of outcomeEntries.entries()) {
      const isOpen = store.openOutcome === status;
      entry.card.classList.toggle("is-open", isOpen);
      entry.btn.setAttribute("aria-expanded", String(isOpen));
      if (isOpen && !entry.rendered) {
        const r = entry.data;
        const mode = /\bxml\b/i.test(r.contentType || "") ? "xml" : "json";
        entry.body.replaceChildren(
          renderSchemaTable(r.schema),
          r.sampleText
            ? lmn("div", { class: "section-label" }, "DETERMINISTIC SHAPE PROJECTION")
            : "",
          r.sampleText ? buildCodePre(r.sampleText, mode) : "",
        );
        entry.rendered = true;
      }
      entry.body.hidden = !isOpen;
    }
  }

  function renderEmpty() {
    mountedMode = "empty";
    mountedDetailKey = "";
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
    const gInput = toGraphInput(store.graph, store.missing);
    const graphSig = JSON.stringify({
      n: gInput.nodes.map((n) => [n.id, n.class]),
      e: gInput.edges.map((e) => [e.from, e.to]),
    });
    const missingSig = JSON.stringify(store.missing);
    const fileOptions = store.files.map((f) => f.path);

    if (
      mountedMode === "dag" &&
      dagMissingSig === missingSig &&
      dagGraphSig === graphSig &&
      dagGraphHost
    ) {
      // Keep graph instance, scroll, and typed recovery drafts intact.
      syncSelectOptions(fileOptions);
      return;
    }

    disposeGraph();
    mountedMode = "dag";
    mountedDetailKey = "";
    dagGraphSig = graphSig;
    dagMissingSig = missingSig;
    dagSelects.clear();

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

    dagGraphHost = lmn("div", { class: "dag-canvas" }, []);
    const initialDir = (bodyEl.clientWidth || window.innerWidth) < 560 ? "TB" : "LR";

    const cards = store.missing.map((missRef) => {
      const saved = recoveryDrafts.get(missRef) || { alias: "", paste: "" };
      recoveryDrafts.set(missRef, saved);

      const selectEl = lmn("select", {
        class: "field-input",
        "aria-label": `Alias target for ${missRef}`,
        do: ({ el, on }) =>
          on("change", () => {
            saved.alias = el.value;
          }),
      });
      dagSelects.set(missRef, selectEl);

      const pasteEl = lmn("textarea", {
        class: "field-input mono paste-area",
        rows: "3",
        placeholder: `Paste raw content for ${missRef}…`,
        "aria-label": `Inline content for ${missRef}`,
        value: saved.paste,
        do: ({ el, on }) =>
          on("input", () => {
            saved.paste = el.value;
          }),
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

    syncSelectOptions(fileOptions);

    bodyEl.replaceChildren(
      store.error ? lmn("div", { class: "err-callout mono" }, store.error) : "",
      lmn(
        "div",
        { class: "section-label" },
        `FAILURE-ONLY DAG (${gInput.nodes.length} ${gInput.nodes.length === 1 ? "node" : "nodes"} · ${gInput.edges.length} ${gInput.edges.length === 1 ? "edge" : "edges"})`,
      ),
      dagGraphHost,
      lmn("div", { class: "section-label" }, "RECOVERY ACTIONS"),
      ...cards,
    );

    mountGraphInstance(dagGraphHost, gInput, initialDir);
    if (typeof ResizeObserver === "function") {
      const host = dagGraphHost;
      dagResizeObserver = new ResizeObserver(() => {
        const w = host.clientWidth;
        if (w <= 0) return;
        const wantDir = w < 560 ? "TB" : "LR";
        if (wantDir !== dagDir) {
          mountGraphInstance(host, gInput, wantDir);
        } else {
          activeGraphEl?.fit();
        }
      });
      dagResizeObserver.observe(host);
    }
  }

  function renderDiffView() {
    const baseLabel = store.entryPath || "active spec";
    if (mountedMode !== "diff" || diffMountedBase !== baseLabel || !diffResultHost) {
      disposeGraph();
      mountedMode = "diff";
      mountedDetailKey = "";
      diffMountedBase = baseLabel;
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
      diffResultHost = lmn("div", { class: "diff-host" }, []);
      bodyEl.replaceChildren(
        lmn("div", { class: "section-label" }, `BASE: ${baseLabel}`),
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
        diffResultHost,
      );
    }

    if (store.diffError) {
      diffResultHost.replaceChildren(lmn("div", { class: "err-callout mono" }, store.diffError));
    } else if (store.diffResult) {
      const breaking = Boolean(store.diffResult.has_breaking);
      diffResultHost.replaceChildren(
        lmn("div", { class: "diff-result" }, [
          lmn(
            "span",
            { class: breaking ? "badge b-delete" : "badge b-get" },
            breaking ? "BREAKING CHANGES" : "NON-BREAKING",
          ),
          buildCodePre(JSON.stringify(store.diffResult, null, 2), "json"),
        ]),
      );
    } else {
      diffResultHost.replaceChildren(
        lmn(
          "p",
          { class: "muted" },
          "Run OP_DIFF inside apic.wasm to inspect breaking vs. additive changes.",
        ),
      );
    }
  }

  function renderDetail() {
    const detail = store.selectedDetail;
    if (!detail?.data) {
      if (store.missing.length > 0) {
        renderDagView();
        return;
      }
      disposeGraph();
      renderEmpty();
      return;
    }

    const detailKey = `${store.entryPath}:${detail.kind}:${detail.idx ?? detail.data.name ?? ""}`;
    if (mountedMode === "detail" && mountedDetailKey === detailKey) {
      if (detail.kind === "operation" || detail.kind === "webhook") {
        syncOutcomes();
      }
      return;
    }

    disposeGraph();
    mountedMode = "detail";
    mountedDetailKey = detailKey;
    outcomeEntries.clear();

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
        s.sampleText ? buildCodePre(s.sampleText, "json") : "",
      );
      return;
    }

    if (detail.kind === "endpoint" || detail.kind === "auth") {
      titleEl.textContent = detail.kind.toUpperCase();
      headActions.replaceChildren();
      bodyEl.replaceChildren(buildCodePre(JSON.stringify(detail.data, null, 2), "json"));
      return;
    }

    const op = detail.data;
    titleEl.textContent = detail.kind === "webhook" ? "WEBHOOK CONTRACT" : "OPERATION CONTRACT";
    headActions.replaceChildren();

    const outcomes = (op.responses || []).map((/** @type {any} */ r) => {
      const toggleBtn = lmn(
        "button",
        {
          type: "button",
          class: "outcome-toggle",
          "aria-expanded": "false",
          do: ({ on }) =>
            on("click", () => {
              store.openOutcome = store.openOutcome === r.status ? "" : r.status;
            }),
        },
        [
          lmn(
            "span",
            {
              class: `badge ${
                r.status.startsWith("2")
                  ? "b-get"
                  : r.status.startsWith("4")
                    ? "b-post"
                    : "b-delete"
              }`,
            },
            `HTTP ${r.status}`,
          ),
          r.contentType ? lmn("span", { class: "mono ct-chip" }, r.contentType) : "",
          lmn("span", { class: "outcome-desc" }, r.description || "Response"),
        ],
      );
      const bodyWrap = lmn("div", { class: "outcome-body", hidden: "hidden" }, []);
      const card = lmn("div", { class: "outcome-card" }, [toggleBtn, bodyWrap]);
      outcomeEntries.set(r.status, {
        card,
        btn: toggleBtn,
        body: bodyWrap,
        rendered: false,
        data: r,
      });
      return card;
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
    syncOutcomes();
  }

  const root = lmn("section", { class: "pane-shell contract-pane" }, [
    lmn("div", { class: "pane-head" }, [titleEl, headActions]),
    bodyEl,
  ]);

  const stop = effect(() => {
    if (store.centerView === "diff") renderDiffView();
    else if (store.centerView === "dag" || store.status === "missing") renderDagView();
    else if (store.status === "empty") {
      disposeGraph();
      renderEmpty();
    } else {
      renderDetail();
    }
  });

  return {
    el: root,
    dispose: () => {
      disposeGraph();
      stop();
    },
  };
}
