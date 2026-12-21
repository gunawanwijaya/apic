// @ts-check

import { graph as createDavisGraph } from "lmnop/davis/vis/graph";
import { lmn } from "lmnop/lmn";
import { effect } from "lmnop/op/signal";
import { buildCodePre } from "../highlight.js";
import { icon } from "../icons.js";
import { renderInlineMd } from "../markdown.js";
import { store } from "../state.js";

/** @param {string} kind */
function renderSchemaKindBadge(kind) {
  const k = String(kind || "schema").toLowerCase();
  const vis =
    k === "union"
      ? { ico: "union", tint: "b-ico-union" }
      : k === "enum"
        ? { ico: "list", tint: "b-ico-enum" }
        : k === "array"
          ? { ico: "brackets", tint: "b-ico-array" }
          : k === "struct"
            ? { ico: "braces", tint: "b-ico-struct" }
            : { ico: "", tint: "" };
  const cls = vis.tint ? `badge b-classifier ${vis.tint}` : "badge b-classifier";
  return lmn(
    "span",
    { class: cls },
    vis.ico ? [icon(vis.ico, 12), k.toUpperCase()] : k.toUpperCase(),
  );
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

/** @param {string} id */
function stripNodePrefix(id) {
  return id.replace(/^(?:ref|schema|op|webhook|path):/, "");
}

/** @param {string} method */
function methodBadgeClass(method) {
  const m = String(method || "").toLowerCase();
  if (["get", "post", "put", "patch", "delete"].includes(m)) return `b-${m}`;
  return "b-custom";
}

/** @param {string} status */
function statusBadgeMeta(status) {
  const s = String(status || "");
  if (s.startsWith("2")) return { cls: "b-ok", ico: "check" };
  if (s.startsWith("3")) return { cls: "b-info", ico: "arrowRight" };
  if (s.startsWith("4")) return { cls: "b-warn", ico: "alert" };
  if (s.startsWith("5")) return { cls: "b-err", ico: "circleX" };
  return { cls: "b-neutral", ico: "info" };
}

/**
 * Normalize depgraph.Report from apic.wasm into davis/vis/graph nodes + edges.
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
 * @param {{
 *   onLoadDemo: () => void,
 *   onOpenPicker: () => void,
 *   onFetchUrl: (url: string, opts: { allowHttp: boolean, proxyUrl: string }) => void,
 *   onMobileExplorer: () => void,
 *   onMobileComposer: () => void,
 *   onInspectPointer: (pointer: string) => Promise<any>,
 *   onJumpToSchema: (schemaName: string, schemaIdx: number) => void,
 *   onMapAlias: (missingRef: string, targetKey: string) => void,
 *   onPasteInline: (missingRef: string, text: string) => void,
 *   onSkipPartial: (missingRef: string) => void,
 *   onExportGraph: () => void,
 *   onRunDiff: () => void,
 *   onSwitchDetail: () => void,
 * }} actions
 */
export function mountContractPane(actions) {
  const mobileExplorerBtn = lmn(
    "button",
    {
      type: "button",
      class: "ghost-btn xs mobile-only",
      "data-mobile-nav": "explorer",
      "aria-label": "Back to Explorer",
      do: ({ on }) => on("click", () => actions.onMobileExplorer()),
    },
    [icon("arrowLeft", 13), " Explorer"],
  );
  const headMain = lmn("div", { class: "pane-head-main" }, [
    lmn("span", { class: "pane-title" }, "CONTRACT"),
  ]);
  const headActions = lmn("div", { class: "pane-head-actions" }, []);
  const bodyEl = lmn("div", { class: "pane-scroll contract-body", tabindex: "-1" }, []);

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
  /** @type {Map<string, { card: HTMLElement, btn: HTMLButtonElement, ctChip: HTMLElement | null, body: HTMLElement, rendered: boolean, data: any }>} */
  const outcomeEntries = new Map();
  /** @type {HTMLElement | null} */
  let diffResultHost = null;
  let diffMountedBase = "";

  /** @param {string} label */
  function setPlainTitle(label) {
    headMain.replaceChildren(lmn("span", { class: "pane-title" }, label));
  }

  /**
   * Build an inline-expandable lazy button + nested target container for a schema pointer.
   * @param {{ label: string, expandPtr: string, schemaName?: string, schemaIdx?: number }} target
   * @param {Set<string>} ancestors
   * @param {number} depth
   */
  function createExpandableControls(target, ancestors, depth) {
    const nestedHost = lmn("div", { class: "schema-nested", hidden: "hidden" }, []);
    let expanded = false;
    let loaded = false;
    const chevWrap = lmn("span", { class: "chev-wrap" }, icon("chevronRight", 13));

    const toggleBtn = lmn(
      "button",
      {
        type: "button",
        class: "type-pill-btn mono",
        title: target.label,
        "aria-expanded": "false",
        do: ({ on }) =>
          on("click", async () => {
            expanded = !expanded;
            toggleBtn.setAttribute("aria-expanded", String(expanded));
            chevWrap.replaceChildren(icon(expanded ? "chevronDown" : "chevronRight", 13));
            nestedHost.hidden = !expanded;
            if (!expanded || loaded) return;

            if (ancestors.has(target.expandPtr) || depth >= 12) {
              nestedHost.replaceChildren(
                lmn("div", { class: "scalar-card" }, [
                  lmn("span", { class: "badge b-warn" }, [icon("alert", 12), "CIRCULAR"]),
                  lmn("span", { class: "mono muted" }, target.label),
                ]),
              );
              loaded = true;
              return;
            }

            nestedHost.replaceChildren(lmn("p", { class: "muted hint-line" }, "Loading schema…"));
            try {
              const child = await actions.onInspectPointer(target.expandPtr);
              const nextAncestors = new Set(ancestors);
              nextAncestors.add(target.expandPtr);
              if (child?.pointer) nextAncestors.add(child.pointer);
              nestedHost.replaceChildren(renderSchemaBlock(child, nextAncestors, depth + 1));
              loaded = true;
            } catch (err) {
              nestedHost.replaceChildren(
                lmn(
                  "div",
                  { class: "err-callout mono" },
                  err instanceof Error ? err.message : String(err),
                ),
              );
            }
          }),
      },
      [chevWrap, lmn("span", { class: "type-pill-label" }, target.label)],
    );

    const jumpBtn =
      target.schemaName && typeof target.schemaIdx === "number" && target.schemaIdx >= 0
        ? lmn(
            "button",
            {
              type: "button",
              class: "icon-link-btn",
              title: `Open schema ${target.schemaName}`,
              "aria-label": `Open schema ${target.schemaName}`,
              do: ({ on }) =>
                on("click", () =>
                  actions.onJumpToSchema(
                    String(target.schemaName),
                    /** @type {number} */ (target.schemaIdx),
                  ),
                ),
            },
            icon("arrowUpRight", 13),
          )
        : "";

    return {
      controls: lmn("span", { class: "type-pill-group" }, [toggleBtn, jumpBtn]),
      nestedHost,
    };
  }

  /**
   * Render a schema block with inline-expandable fields, array items, unions, and descriptions.
   * @param {any} schema
   * @param {Set<string>} [ancestors]
   * @param {number} [depth]
   * @returns {HTMLElement}
   */
  function renderSchemaBlock(schema, ancestors = new Set(), depth = 0) {
    if (!schema) return lmn("p", { class: "muted" }, "No schema body.");
    const curAncestors = new Set(ancestors);
    if (schema.pointer) curAncestors.add(schema.pointer);

    const fields = Array.isArray(schema.fields) ? schema.fields : [];

    // Array schema: show Array of <item> and inline item definition directly when pre-populated.
    if (fields.length === 0 && schema.arrayItem) {
      const item = schema.arrayItem;
      const children = [];
      if (item.summary) {
        children.push(
          lmn("div", { class: "array-head" }, [
            lmn("span", { class: "badge b-array" }, "ARRAY OF"),
            lmn("span", { class: "mono field-type" }, item.label),
            item.schemaName && item.schemaIdx >= 0
              ? lmn(
                  "button",
                  {
                    type: "button",
                    class: "icon-link-btn",
                    title: `Open schema ${item.schemaName}`,
                    "aria-label": `Open schema ${item.schemaName}`,
                    do: ({ on }) =>
                      on("click", () => actions.onJumpToSchema(item.schemaName, item.schemaIdx)),
                  },
                  icon("arrowUpRight", 13),
                )
              : "",
          ]),
          lmn(
            "div",
            { class: "schema-nested" },
            renderSchemaBlock(item.summary, curAncestors, depth + 1),
          ),
        );
      } else if (item.expandPtr) {
        const exp = createExpandableControls(
          {
            label: item.label,
            expandPtr: item.expandPtr,
            schemaName: item.schemaName,
            schemaIdx: item.schemaIdx,
          },
          curAncestors,
          depth,
        );
        children.push(
          lmn("div", { class: "array-head" }, [
            lmn("span", { class: "badge b-array" }, "ARRAY OF"),
            exp.controls,
          ]),
          exp.nestedHost,
        );
      } else {
        children.push(
          lmn("div", { class: "scalar-card" }, [
            lmn("span", { class: "badge b-array" }, "ARRAY"),
            lmn("span", { class: "mono" }, `array<${item.label}>`),
          ]),
        );
      }
      return lmn("div", { class: "schema-block" }, children);
    }

    // Union schema (oneOf / anyOf)
    if (fields.length === 0 && Array.isArray(schema.variants) && schema.variants.length > 0) {
      const kindLabel = schema.unionKind === "oneOf" ? "ONE OF" : "ANY OF";
      const variantWord = schema.variants.length === 1 ? "variant" : "variants";
      return lmn("div", { class: "schema-block" }, [
        lmn("div", { class: "array-head" }, [
          lmn("span", { class: "badge b-classifier b-ico-union" }, [icon("union", 12), kindLabel]),
          lmn("span", { class: "muted hint-line" }, `${schema.variants.length} ${variantWord}`),
        ]),
        lmn(
          "div",
          { class: "schema-rows" },
          schema.variants.map((/** @type {any} */ v, /** @type {number} */ idx) => {
            const exp = v.expandPtr
              ? createExpandableControls(
                  {
                    label: v.label,
                    expandPtr: v.expandPtr,
                    schemaName: v.schemaName,
                    schemaIdx: v.schemaIdx,
                  },
                  curAncestors,
                  depth,
                )
              : null;
            return lmn("div", { class: "schema-row" }, [
              lmn("div", { class: "schema-row-top" }, [
                lmn("span", { class: "schema-row-left" }, [
                  lmn("span", { class: "flag is-opt" }, `#${idx + 1}`),
                  exp ? "" : lmn("span", { class: "field-name mono" }, v.label),
                ]),
                exp ? exp.controls : lmn("span", { class: "field-type mono" }, v.kind),
              ]),
              v.description
                ? lmn("div", { class: "schema-row-desc" }, renderInlineMd(v.description))
                : "",
              exp ? exp.nestedHost : "",
            ]);
          }),
        ),
      ]);
    }

    // Free-form object map (additionalProperties)
    if (fields.length === 0 && schema.mapValue) {
      const mv = schema.mapValue;
      const exp = mv.expandPtr
        ? createExpandableControls(
            {
              label: mv.type,
              expandPtr: mv.expandPtr,
              schemaName: mv.schemaName,
              schemaIdx: mv.schemaIdx,
            },
            curAncestors,
            depth,
          )
        : null;
      return lmn("div", { class: "schema-block" }, [
        lmn("div", { class: "scalar-card" }, [
          lmn("span", { class: "badge b-classifier b-ico-struct" }, [icon("braces", 12), "MAP"]),
          exp
            ? lmn("span", { class: "map-sig mono" }, ["{ [string]: ", exp.controls, " }"])
            : lmn("span", { class: "mono" }, `{ [string]: ${mv.type} }`),
          schema.nullable ? lmn("span", { class: "muted mono" }, "nullable") : "",
        ]),
        exp ? exp.nestedHost : "",
      ]);
    }

    // Scalar / enum schema
    if (fields.length === 0) {
      const meta = [];
      if (schema.nullable) meta.push("nullable");
      if (schema.minimum) meta.push(`>= ${schema.minimum}`);
      if (schema.maximum) meta.push(`<= ${schema.maximum}`);
      if (schema.pattern) meta.push(`/${schema.pattern}/`);
      const kindStr = String(schema.kind || "schema");
      const distinctName =
        schema.name && schema.name.toLowerCase() !== kindStr.toLowerCase() ? schema.name : "";
      const enumVals = Array.isArray(schema.enumValues) ? schema.enumValues : [];
      return lmn("div", { class: "scalar-card" }, [
        renderSchemaKindBadge(kindStr),
        distinctName ? lmn("span", { class: "mono" }, distinctName) : "",
        meta.length ? lmn("span", { class: "muted mono" }, meta.join(" · ")) : "",
        enumVals.length
          ? lmn("div", { class: "enum-chips" }, [
              enumVals.length === 1 ? lmn("span", { class: "enum-label" }, "const") : "",
              ...enumVals.map((/** @type {any} */ v) =>
                lmn("code", { class: "enum-chip" }, String(v)),
              ),
            ])
          : "",
      ]);
    }

    // Struct / object fields table
    return lmn("div", { class: "schema-rows" }, [
      ...fields.map((/** @type {any} */ f) => {
        const notes = [];
        if (f.format) notes.push(f.format);
        if (f.minimum) notes.push(`>= ${f.minimum}`);
        if (f.maximum) notes.push(`<= ${f.maximum}`);
        if (f.pattern) notes.push(`/${f.pattern}/`);
        const fEnums = Array.isArray(f.enumValues) ? f.enumValues : [];

        const exp = f.expandPtr
          ? createExpandableControls(
              {
                label: f.type,
                expandPtr: f.expandPtr,
                schemaName: f.schemaName,
                schemaIdx: f.schemaIdx,
              },
              curAncestors,
              depth,
            )
          : null;

        return lmn("div", { class: "schema-row" }, [
          lmn("div", { class: "schema-row-top" }, [
            lmn("span", { class: "schema-row-left" }, [
              reqDot(Boolean(f.required)),
              lmn("span", { class: "field-name mono" }, f.name),
              f.deprecated ? lmn("span", { class: "flag is-warn" }, "deprecated") : "",
            ]),
            exp ? exp.controls : lmn("span", { class: "field-type mono" }, f.type),
          ]),
          f.description
            ? lmn("div", { class: "schema-row-desc" }, renderInlineMd(f.description))
            : "",
          notes.length ? lmn("div", { class: "field-meta mono" }, notes.join(" · ")) : "",
          fEnums.length
            ? lmn("div", { class: "enum-chips" }, [
                lmn("span", { class: "enum-label" }, fEnums.length === 1 ? "const" : "enum"),
                ...fEnums.map((/** @type {any} */ v) =>
                  lmn("code", { class: "enum-chip" }, String(v)),
                ),
              ])
            : "",
          exp ? exp.nestedHost : "",
        ]);
      }),
      schema.truncatedCount > 0
        ? lmn(
            "div",
            { class: "schema-row muted hint-line" },
            `Showing ${fields.length} of ${schema.totalFields} fields (+${schema.truncatedCount} more).`,
          )
        : "",
    ]);
  }

  /**
   * Render a media-selectable schema + example payload block using strict declared pills.
   * @param {Array<{ contentType: string, schema: any, sampleText: string }>} mediaList
   * @param {boolean} showSample
   * @param {(ct: string) => void} [onSelect]
   */
  function renderMediaContent(mediaList, showSample, onSelect) {
    if (!mediaList || mediaList.length === 0) return lmn("div", {}, []);
    let activeIdx = 0;
    const contentHost = lmn("div", { class: "media-content-host" }, []);

    const paint = () => {
      const m = mediaList[activeIdx];
      const mode = /\bxml\b/i.test(m.contentType || "") ? "xml" : "json";
      contentHost.replaceChildren(
        renderSchemaBlock(m.schema),
        showSample && m.sampleText ? lmn("div", { class: "section-label" }, "EXAMPLE PAYLOAD") : "",
        showSample && m.sampleText ? buildCodePre(m.sampleText, mode) : "",
      );
    };

    paint();
    if (mediaList.length === 1) return contentHost;

    const tabs = lmn(
      "div",
      { class: "pill-row media-tabs", role: "tablist", "aria-label": "Declared media types" },
      mediaList.map((m, i) =>
        lmn(
          "button",
          {
            type: "button",
            role: "tab",
            class: `pill-btn mono${i === 0 ? " is-active" : ""}`,
            "aria-selected": String(i === 0),
            "data-media-idx": String(i),
            do: ({ on }) =>
              on("click", () => {
                if (activeIdx === i) return;
                activeIdx = i;
                for (const btn of tabs.querySelectorAll("[data-media-idx]")) {
                  const act = btn.getAttribute("data-media-idx") === String(i);
                  btn.classList.toggle("is-active", act);
                  btn.setAttribute("aria-selected", String(act));
                }
                paint();
                onSelect?.(m.contentType);
              }),
          },
          m.contentType,
        ),
      ),
    );
    return lmn("div", { class: "media-wrap" }, [tabs, contentHost]);
  }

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
        const hdrs = Array.isArray(r.headers) && r.headers.length > 0 ? r.headers : null;
        const mediaList =
          Array.isArray(r.media) && r.media.length > 0
            ? r.media
            : r.schema || r.sampleText
              ? [{ contentType: r.contentType, schema: r.schema, sampleText: r.sampleText }]
              : [];
        entry.body.replaceChildren(
          hdrs
            ? lmn("div", { class: "resp-headers" }, [
                lmn("div", { class: "section-label" }, "RESPONSE HEADERS"),
                lmn(
                  "div",
                  { class: "schema-rows" },
                  hdrs.map((/** @type {any} */ h) =>
                    lmn("div", { class: "schema-row" }, [
                      lmn("div", { class: "schema-row-top" }, [
                        lmn("span", { class: "schema-row-left" }, [
                          reqDot(Boolean(h.required)),
                          lmn("span", { class: "field-name mono" }, h.name),
                        ]),
                        lmn("span", { class: "field-type mono" }, h.type),
                      ]),
                      h.description
                        ? lmn("div", { class: "schema-row-desc" }, renderInlineMd(h.description))
                        : "",
                    ]),
                  ),
                ),
              ])
            : "",
          mediaList.length > 0
            ? renderMediaContent(mediaList, true, (ct) => {
                if (entry.ctChip) entry.ctChip.textContent = ct;
              })
            : lmn("p", { class: "muted hint-line" }, "No response payload."),
        );
        entry.rendered = true;
      }
      entry.body.hidden = !isOpen;
    }
  }

  function renderEmpty() {
    mountedMode = "empty";
    mountedDetailKey = "";
    setPlainTitle("CONTRACT");
    headActions.replaceChildren();
    const emptyUrlInput = lmn("input", {
      id: "apic-empty-url",
      name: "emptyRemoteUrl",
      type: "url",
      autocomplete: "off",
      class: "field-input mono",
      placeholder: "https://petstore3.swagger.io/api/v3/openapi.json",
      "aria-label": "Fetch specification URL",
    });
    const emptyAllowCheck = lmn("input", {
      id: "apic-empty-allow-http",
      name: "emptyAllowHttp",
      type: "checkbox",
    });

    bodyEl.replaceChildren(
      lmn("div", { class: "empty-card" }, [
        lmn("h2", {}, "apic Inspector"),
        lmn(
          "p",
          { class: "muted hint-line" },
          "Drop OpenAPI 3.0–3.2, Swagger 2.0, WSDL 1.1, XSD 1.0, or a .zip archive anywhere on this window.",
        ),
        lmn("div", { class: "empty-actions" }, [
          lmn(
            "button",
            {
              type: "button",
              class: "primary-btn",
              do: ({ on }) => on("click", () => actions.onLoadDemo()),
            },
            [icon("bolt", 15), " Load Demo Spec"],
          ),
          lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn",
              do: ({ on }) => on("click", () => actions.onOpenPicker()),
            },
            [icon("upload", 15), " Open Files / .zip"],
          ),
        ]),
        lmn("hr", { class: "contract-divider" }),
        lmn("div", { class: "section-label" }, "OR FETCH REMOTE SPEC (OPT-IN)"),
        lmn("div", { class: "recovery-row" }, [
          emptyUrlInput,
          lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn sm",
              do: ({ on }) =>
                on("click", () => {
                  const u = emptyUrlInput.value.trim();
                  if (!u) return;
                  actions.onFetchUrl(u, { allowHttp: emptyAllowCheck.checked, proxyUrl: "" });
                }),
            },
            "Fetch URL",
          ),
        ]),
        lmn("label", { class: "check-row", for: "apic-empty-allow-http" }, [
          emptyAllowCheck,
          "Allow remote HTTP fetch",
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
      syncSelectOptions(fileOptions);
      return;
    }

    disposeGraph();
    mountedMode = "dag";
    mountedDetailKey = "";
    dagGraphSig = graphSig;
    dagMissingSig = missingSig;
    dagSelects.clear();

    setPlainTitle("UNRESOLVED DEPENDENCIES");
    headActions.replaceChildren(
      store.graph
        ? lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn xs",
              do: ({ on }) => on("click", () => actions.onExportGraph()),
            },
            [icon("file", 13), " DAG JSON"],
          )
        : "",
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

    const cards = store.missing.map((missRef, idx) => {
      const saved = recoveryDrafts.get(missRef) || { alias: "", paste: "" };
      recoveryDrafts.set(missRef, saved);

      const selectEl = lmn("select", {
        id: `apic-dag-alias-${idx}`,
        name: `dagAlias_${idx}`,
        class: "field-input",
        "aria-label": `Alias target for ${missRef}`,
        do: ({ el, on }) =>
          on("change", () => {
            saved.alias = el.value;
          }),
      });
      dagSelects.set(missRef, selectEl);

      const pasteEl = lmn("textarea", {
        id: `apic-dag-paste-${idx}`,
        name: `dagPaste_${idx}`,
        class: "field-input mono paste-area",
        rows: "3",
        placeholder: `Paste raw content for ${missRef}…`,
        "aria-label": `Inline content for ${missRef}`,
        do: ({ el, on }) => {
          el.value = saved.paste;
          return on("input", () => {
            saved.paste = el.value;
          });
        },
      });

      return lmn("div", { class: "recovery-card" }, [
        lmn("div", { class: "recovery-head" }, [
          lmn("span", { class: "badge b-err" }, [icon("circleX", 12), "MISSING"]),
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
            [icon("upload", 14), " Upload / .zip"],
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
    const baseLabel = store.hasSpec ? store.entryPath || "active spec" : "none loaded";
    if (mountedMode !== "diff" || diffMountedBase !== baseLabel || !diffResultHost) {
      disposeGraph();
      mountedMode = "diff";
      mountedDetailKey = "";
      diffMountedBase = baseLabel;
      setPlainTitle("SEMANTIC DIFF");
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
        id: "apic-diff-head",
        name: "diffHead",
        class: "field-input mono diff-area",
        rows: "9",
        placeholder: "Paste head OpenAPI/Swagger/WSDL/XSD spec to compare against the active spec…",
        "aria-label": "Head specification text for diff",
        do: ({ el, on }) => {
          el.value = store.diffHeadText;
          return on("input", () => {
            store.diffHeadText = el.value;
          });
        },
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
          lmn("span", { class: breaking ? "badge b-err" : "badge b-ok" }, [
            icon(breaking ? "circleX" : "check", 12),
            breaking ? "BREAKING CHANGES" : "NON-BREAKING",
          ]),
          buildCodePre(JSON.stringify(store.diffResult, null, 2), "json"),
        ]),
      );
    } else {
      diffResultHost.replaceChildren(
        lmn(
          "p",
          { class: "muted" },
          store.hasSpec
            ? "Run OP_DIFF inside apic.wasm to inspect breaking vs. additive changes."
            : "Load a base specification first, then paste a head spec to run OP_DIFF.",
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
      headMain.replaceChildren(
        renderSchemaKindBadge(s.kind || "schema"),
        lmn("span", { class: "pane-op-path mono", title: s.name || "Schema" }, s.name || "Schema"),
      );
      headActions.replaceChildren();
      bodyEl.replaceChildren(
        s.description ? lmn("p", { class: "muted op-summary" }, renderInlineMd(s.description)) : "",
        renderSchemaBlock(s),
        s.sampleText ? lmn("div", { class: "section-label" }, "EXAMPLE PAYLOAD") : "",
        s.sampleText ? buildCodePre(s.sampleText, "json") : "",
      );
      return;
    }

    if (detail.kind === "endpoint" || detail.kind === "auth") {
      setPlainTitle(detail.kind.toUpperCase());
      headActions.replaceChildren();
      bodyEl.replaceChildren(buildCodePre(JSON.stringify(detail.data, null, 2), "json"));
      return;
    }

    const op = detail.data;
    headMain.replaceChildren(
      lmn("span", { class: `badge ${methodBadgeClass(op.method)}` }, op.method.toUpperCase()),
      lmn("span", { class: "pane-op-path mono", title: op.path }, op.path),
    );
    headActions.replaceChildren(
      detail.kind === "webhook" ? lmn("span", { class: "badge b-hook" }, "WEBHOOK") : "",
      lmn(
        "button",
        {
          type: "button",
          class: "primary-btn xs mobile-only",
          "data-mobile-nav": "composer",
          "aria-label": "Open Composer",
          do: ({ on }) => on("click", () => actions.onMobileComposer()),
        },
        ["Compose ", icon("arrowRight", 13)],
      ),
    );

    const outcomes = (op.responses || []).map((/** @type {any} */ r) => {
      const meta = statusBadgeMeta(r.status);
      const ctChip = r.contentType ? lmn("span", { class: "mono ct-chip" }, r.contentType) : null;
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
          lmn("span", { class: `badge ${meta.cls}` }, [icon(meta.ico, 12), `HTTP ${r.status}`]),
          ctChip || "",
          lmn("span", { class: "outcome-desc" }, r.description || "Response"),
        ],
      );
      const bodyWrap = lmn("div", { class: "outcome-body", hidden: "hidden" }, []);
      const card = lmn("div", { class: "outcome-card" }, [toggleBtn, bodyWrap]);
      outcomeEntries.set(r.status, {
        card,
        btn: toggleBtn,
        ctChip,
        body: bodyWrap,
        rendered: false,
        data: r,
      });
      return card;
    });

    const reqMediaList =
      Array.isArray(op.requestMedia) && op.requestMedia.length > 0
        ? op.requestMedia
        : op.requestSchema
          ? [
              {
                contentType: op.requestContentType || "application/json",
                schema: op.requestSchema,
                sampleText: op.requestSampleText || "",
              },
            ]
          : [];

    const reqSection =
      reqMediaList.length > 0
        ? lmn("section", { class: "contract-section is-request" }, [
            lmn("div", { class: "section-heading" }, [
              lmn("div", { class: "section-head-left" }, [
                lmn("span", { class: "badge b-classifier" }, [
                  icon("arrowRight", 12),
                  "REQUEST PAYLOAD",
                ]),
                reqMediaList.length === 1
                  ? lmn(
                      "span",
                      { class: "muted mono ct-inline" },
                      reqMediaList[0].contentType || "body",
                    )
                  : "",
                op.requestRequired ? reqDot(true) : "",
              ]),
            ]),
            renderMediaContent(reqMediaList, false),
          ])
        : "";

    bodyEl.replaceChildren(
      op.id
        ? lmn("div", { class: "op-meta-row" }, [
            lmn("span", { class: "op-id-chip mono", title: op.id }, op.id),
          ])
        : "",
      op.summary ? lmn("p", { class: "muted op-summary" }, renderInlineMd(op.summary)) : "",
      reqSection,
      reqSection ? lmn("hr", { class: "contract-divider" }) : "",
      lmn("section", { class: "contract-section is-responses" }, [
        lmn("div", { class: "section-heading" }, [
          lmn("span", { class: "badge b-classifier" }, [
            icon("arrowLeft", 12),
            `RESPONSES · ${outcomes.length}`,
          ]),
        ]),
        ...outcomes,
      ]),
    );
    syncOutcomes();
  }

  const root = lmn("section", { class: "pane-shell contract-pane" }, [
    lmn("div", { class: "pane-head" }, [mobileExplorerBtn, headMain, headActions]),
    bodyEl,
  ]);

  const stop = effect(() => {
    const hadFocus = Boolean(document.activeElement && bodyEl.contains(document.activeElement));
    if (store.centerView === "diff") renderDiffView();
    else if (store.centerView === "dag" || store.status === "missing") renderDagView();
    else if (store.status === "empty") {
      disposeGraph();
      renderEmpty();
    } else {
      renderDetail();
    }
    if (hadFocus && !root.contains(document.activeElement)) {
      const firstInteractive = /** @type {HTMLElement | null} */ (
        bodyEl.querySelector(".type-pill-btn, .outcome-toggle, .pill-btn")
      );
      if (firstInteractive && firstInteractive.offsetParent !== null) {
        firstInteractive.focus();
      } else {
        bodyEl.focus();
      }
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
