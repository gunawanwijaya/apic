// @ts-check

import { lmn } from "lmnop/lmn";
import { effect } from "lmnop/op/signal";
import { icon } from "./icons.js";
import { applyDensity, applyTheme, persistPrefs, store } from "./state.js";

/**
 * @param {{
 *   onUploadFiles: (files: FileList) => void,
 *   onFetchUrl: (url: string, opts: { allowHttp: boolean, proxyUrl: string }) => void,
 *   onRecompile: () => void,
 *   onToggleOpfs: (enabled: boolean) => void,
 *   onClearOpfs: () => void,
 *   onRecycleWorker: () => void,
 * }} actions
 */
export function mountOptionsDrawer(actions) {
  const urlInput = lmn("input", {
    type: "url",
    class: "field-input mono",
    placeholder: "https://petstore3.swagger.io/api/v3/openapi.json",
    "aria-label": "Remote specification URL",
  });
  const proxyInput = lmn("input", {
    type: "url",
    class: "field-input mono",
    placeholder: "Optional CORS proxy prefix",
    "aria-label": "CORS proxy URL prefix",
  });
  const allowHttpCheck = lmn("input", { type: "checkbox" });
  const opfsCheck = lmn("input", {
    type: "checkbox",
    checked: store.opfsPersist ? "checked" : undefined,
    do: ({ el, on }) =>
      on("change", () => {
        store.opfsPersist = el.checked;
        persistPrefs();
        actions.onToggleOpfs(el.checked);
      }),
  });

  const fileInput = lmn("input", {
    type: "file",
    multiple: "multiple",
    accept: ".json,.yaml,.yml,.wsdl,.xsd,.xml,.zip",
    hidden: "hidden",
    do: ({ el, on }) =>
      on("change", () => {
        if (el.files && el.files.length > 0) actions.onUploadFiles(el.files);
        el.value = "";
      }),
  });

  const dirInput = lmn("input", {
    type: "file",
    webkitdirectory: "webkitdirectory",
    multiple: "multiple",
    hidden: "hidden",
    do: ({ el, on }) =>
      on("change", () => {
        if (el.files && el.files.length > 0) actions.onUploadFiles(el.files);
        el.value = "";
      }),
  });

  const drawer = lmn(
    "aside",
    { class: "options-drawer", role: "dialog", "aria-label": "Inspector Options" },
    [
      lmn("div", { class: "pane-head" }, [
        lmn("span", { class: "pane-title" }, "OPTIONS"),
        lmn(
          "button",
          {
            type: "button",
            class: "ghost-btn xs",
            "aria-label": "Close options",
            do: ({ on }) =>
              on("click", () => {
                store.optionsOpen = false;
              }),
          },
          icon("close", 14),
        ),
      ]),
      lmn("div", { class: "pane-scroll options-body" }, [
        lmn("div", { class: "opt-group" }, [
          lmn("div", { class: "section-label" }, "THEME"),
          lmn(
            "div",
            { class: "seg-row" },
            ["system", "light", "dark"].map((t) =>
              lmn(
                "button",
                {
                  type: "button",
                  class: "seg-btn",
                  "data-theme-opt": t,
                  do: ({ on }) => on("click", () => applyTheme(/** @type {any} */ (t))),
                },
                t[0].toUpperCase() + t.slice(1),
              ),
            ),
          ),
        ]),
        lmn("div", { class: "opt-group" }, [
          lmn("div", { class: "section-label" }, "DENSITY"),
          lmn(
            "div",
            { class: "seg-row" },
            ["comfort", "compact"].map((d) =>
              lmn(
                "button",
                {
                  type: "button",
                  class: "seg-btn",
                  "data-density-opt": d,
                  do: ({ on }) => on("click", () => applyDensity(/** @type {any} */ (d))),
                },
                d[0].toUpperCase() + d.slice(1),
              ),
            ),
          ),
        ]),
        lmn("div", { class: "opt-group" }, [
          lmn("div", { class: "section-label" }, "COMPILER MODE & TARGET"),
          lmn(
            "div",
            { class: "seg-row" },
            ["strict", "partial"].map((m) =>
              lmn(
                "button",
                {
                  type: "button",
                  class: "seg-btn",
                  "data-mode-opt": m,
                  do: ({ on }) =>
                    on("click", () => {
                      store.mode = /** @type {any} */ (m);
                      persistPrefs();
                      actions.onRecompile();
                    }),
                },
                m === "strict" ? "Strict" : "Partial",
              ),
            ),
          ),
          lmn(
            "div",
            { class: "seg-row" },
            ["3.2", "3.1"].map((v) =>
              lmn(
                "button",
                {
                  type: "button",
                  class: "seg-btn",
                  "data-target-opt": v,
                  do: ({ on }) =>
                    on("click", () => {
                      store.target = /** @type {any} */ (v);
                      persistPrefs();
                      actions.onRecompile();
                    }),
                },
                `OAS ${v}`,
              ),
            ),
          ),
        ]),
        lmn("div", { class: "opt-group" }, [
          lmn("div", { class: "section-label" }, "LOCAL FILES / FOLDER / .ZIP"),
          lmn("div", { class: "empty-actions" }, [
            lmn(
              "button",
              {
                type: "button",
                class: "primary-btn sm",
                do: ({ on }) => on("click", () => fileInput.click()),
              },
              [icon("upload", 13), " Files / .zip"],
            ),
            lmn(
              "button",
              {
                type: "button",
                class: "ghost-btn sm",
                do: ({ on }) => on("click", () => dirInput.click()),
              },
              "Folder",
            ),
          ]),
          fileInput,
          dirInput,
        ]),
        lmn("div", { class: "opt-group" }, [
          lmn("div", { class: "section-label" }, "REMOTE URL FETCH (OPT-IN)"),
          urlInput,
          proxyInput,
          lmn("label", { class: "check-row" }, [allowHttpCheck, "Allow remote HTTP fetch"]),
          lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn sm",
              do: ({ on }) =>
                on("click", () => {
                  if (!urlInput.value.trim()) return;
                  actions.onFetchUrl(urlInput.value.trim(), {
                    allowHttp: allowHttpCheck.checked,
                    proxyUrl: proxyInput.value.trim(),
                  });
                }),
            },
            "Fetch URL",
          ),
        ]),
        lmn("div", { class: "opt-group" }, [
          lmn("div", { class: "section-label" }, "OPFS CACHE & WORKER"),
          lmn("label", { class: "check-row" }, [opfsCheck, "Persist uploaded files in OPFS"]),
          lmn("div", { class: "empty-actions" }, [
            lmn(
              "button",
              {
                type: "button",
                class: "ghost-btn sm",
                do: ({ on }) => on("click", () => actions.onClearOpfs()),
              },
              [icon("trash", 13), " Clear OPFS"],
            ),
            lmn(
              "button",
              {
                type: "button",
                class: "ghost-btn sm",
                do: ({ on }) => on("click", () => actions.onRecycleWorker()),
              },
              [icon("refresh", 13), " Recycle WASM"],
            ),
          ]),
        ]),
      ]),
    ],
  );

  const backdrop = lmn("div", {
    class: "options-backdrop",
    do: ({ on }) =>
      on("click", () => {
        store.optionsOpen = false;
      }),
  });

  const stop = effect(() => {
    backdrop.hidden = !store.optionsOpen;
    drawer.hidden = !store.optionsOpen;
    opfsCheck.checked = store.opfsPersist;
    for (const b of drawer.querySelectorAll("[data-theme-opt]")) {
      b.classList.toggle("is-active", b.getAttribute("data-theme-opt") === store.theme);
    }
    for (const b of drawer.querySelectorAll("[data-density-opt]")) {
      b.classList.toggle("is-active", b.getAttribute("data-density-opt") === store.density);
    }
    for (const b of drawer.querySelectorAll("[data-mode-opt]")) {
      b.classList.toggle("is-active", b.getAttribute("data-mode-opt") === store.mode);
    }
    for (const b of drawer.querySelectorAll("[data-target-opt]")) {
      b.classList.toggle("is-active", b.getAttribute("data-target-opt") === store.target);
    }
  });

  return {
    els: [backdrop, drawer],
    openFilePicker: () => fileInput.click(),
    dispose: stop,
  };
}
