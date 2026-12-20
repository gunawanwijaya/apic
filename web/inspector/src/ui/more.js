// @ts-check

import { lmn } from "lmnop/lmn";
import { effect } from "lmnop/op/signal";
import { icon } from "./icons.js";
import { persistPrefs, store } from "./state.js";

/**
 * @param {{
 *   triggerEl: HTMLButtonElement,
 *   onUploadFiles: (files: FileList) => void,
 *   onFetchUrl: (url: string, opts: { allowHttp: boolean, proxyUrl: string }) => void,
 *   onToggleOpfs: (enabled: boolean) => void,
 *   onClearOpfs: () => void,
 *   onClearWorkspace: () => void,
 *   onRecycleWorker: () => void,
 * }} actions
 */
export function mountMorePopover(actions) {
  const urlInput = lmn("input", {
    type: "url",
    class: "field-input mono",
    placeholder: "https://petstore3.swagger.io/api/v3/openapi.json",
    "aria-label": "Remote specification URL",
  });
  const proxyInput = lmn("input", {
    type: "url",
    class: "field-input mono",
    placeholder: "https://proxy.example/?url=",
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

  const popover = lmn(
    "div",
    {
      class: "more-popover",
      role: "dialog",
      "aria-label": "More workspace actions",
      hidden: "hidden",
    },
    [
      lmn("div", { class: "opt-group" }, [
        lmn("div", { class: "section-label" }, "FOLDER UPLOAD"),
        lmn(
          "button",
          {
            type: "button",
            class: "ghost-btn sm",
            do: ({ on }) =>
              on("click", () => {
                store.moreOpen = false;
                dirInput.click();
              }),
          },
          [icon("upload", 13), " Open Folder…"],
        ),
      ]),
      lmn("div", { class: "opt-group" }, [
        lmn("div", { class: "section-label" }, "REMOTE URL FETCH (OPT-IN)"),
        urlInput,
        proxyInput,
        lmn("span", { class: "hint-line" }, "Target URL is URI-encoded and appended to prefix."),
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
        lmn("div", { class: "section-label" }, "WORKSPACE & OPFS"),
        lmn("label", { class: "check-row" }, [opfsCheck, "Persist uploaded files in OPFS"]),
        lmn("div", { class: "pop-actions" }, [
          lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn sm",
              do: ({ on }) =>
                on("click", () => {
                  store.moreOpen = false;
                  actions.onClearWorkspace();
                }),
            },
            [icon("trash", 13), " Clear Workspace"],
          ),
          lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn sm",
              do: ({ on }) => on("click", () => actions.onClearOpfs()),
            },
            "Clear OPFS",
          ),
          lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn sm",
              do: ({ on }) =>
                on("click", () => {
                  store.moreOpen = false;
                  actions.onRecycleWorker();
                }),
            },
            [icon("refresh", 13), " Recycle WASM"],
          ),
        ]),
      ]),
    ],
  );

  function positionPopover() {
    const rect = actions.triggerEl.getBoundingClientRect();
    popover.style.top = `${Math.round(rect.bottom + 6)}px`;
  }

  /** @param {KeyboardEvent} ev */
  const onKeydown = (ev) => {
    if (ev.key === "Escape" && store.moreOpen) {
      ev.preventDefault();
      store.moreOpen = false;
      actions.triggerEl.focus();
    }
  };

  /** @param {PointerEvent} ev */
  const onPointerDown = (ev) => {
    if (!store.moreOpen) return;
    const target = /** @type {Node | null} */ (ev.target);
    if (!target) return;
    if (popover.contains(target) || actions.triggerEl.contains(target)) return;
    store.moreOpen = false;
  };

  window.addEventListener("keydown", onKeydown);
  window.addEventListener("pointerdown", onPointerDown);
  window.addEventListener("resize", () => {
    if (store.moreOpen) positionPopover();
  });

  const stop = effect(() => {
    const open = store.moreOpen;
    popover.hidden = !open;
    actions.triggerEl.setAttribute("aria-expanded", String(open));
    opfsCheck.checked = store.opfsPersist;
    if (open) positionPopover();
  });

  return {
    els: [popover, fileInput, dirInput],
    openFilePicker: () => fileInput.click(),
    dispose: () => {
      window.removeEventListener("keydown", onKeydown);
      window.removeEventListener("pointerdown", onPointerDown);
      stop();
    },
  };
}
