// @ts-check

import { lmn } from "lmnop/lmn";
import { effect } from "lmnop/op/signal";
import { icon } from "./icons.js";
import { persistPrefs, showToast, store } from "./state.js";

/**
 * @param {{
 *   triggerEl: HTMLButtonElement,
 *   onUploadFiles: (files: FileList) => void,
 *   onFetchUrl: (url: string, opts: { allowHttp: boolean, proxyUrl: string }) => void,
 *   onExportSpec: () => void,
 *   onOpenDiff: () => void,
 *   onSetMode: (mode: "strict" | "partial") => void,
 *   onToggleOpfs: (enabled: boolean) => void,
 *   onClearWorkspace: () => void,
 *   onRecycleWorker: () => void,
 * }} actions
 */
export function mountMorePopover(actions) {
  const urlInput = lmn("input", {
    id: "apic-remote-url",
    name: "remoteUrl",
    type: "url",
    autocomplete: "off",
    class: "field-input mono",
    placeholder: "https://petstore3.swagger.io/api/v3/openapi.json",
    "aria-label": "Remote specification URL",
  });
  const proxyInput = lmn("input", {
    id: "apic-proxy-url",
    name: "proxyUrl",
    type: "url",
    autocomplete: "off",
    class: "field-input mono",
    placeholder: "https://proxy.example/?url=",
    "aria-label": "CORS proxy URL prefix",
  });
  const allowHttpCheck = lmn("input", {
    id: "apic-allow-http",
    name: "allowHttp",
    type: "checkbox",
  });
  const opfsCheck = lmn("input", {
    id: "apic-opfs-persist",
    name: "opfsPersist",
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
    id: "apic-file-upload",
    name: "files",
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
    id: "apic-dir-upload",
    name: "directory",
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

  /** @param {string} cmd */
  function copyCli(cmd) {
    navigator.clipboard
      ?.writeText(cmd)
      .then(() => showToast("Copied CLI command", "ok"))
      .catch(() => showToast("Clipboard blocked", "err"));
  }

  const oas31Btn = lmn(
    "button",
    {
      type: "button",
      class: "top-seg-btn mono",
      "data-export-target": "3.1",
      "aria-pressed": "false",
      do: ({ on }) =>
        on("click", () => {
          store.target = "3.1";
          persistPrefs();
        }),
    },
    "3.1",
  );
  const oas32Btn = lmn(
    "button",
    {
      type: "button",
      class: "top-seg-btn mono",
      "data-export-target": "3.2",
      "aria-pressed": "true",
      do: ({ on }) =>
        on("click", () => {
          store.target = "3.2";
          persistPrefs();
        }),
    },
    "3.2",
  );
  const exportBtn = lmn(
    "button",
    {
      type: "button",
      class: "ghost-btn sm",
      title: "Download normalized OpenAPI JSON",
      "aria-label": "Download normalized OpenAPI JSON",
      disabled: "disabled",
      do: ({ on }) => on("click", () => actions.onExportSpec()),
    },
    [icon("download", 14), " Download JSON"],
  );

  const strictModeBtn = lmn(
    "button",
    {
      type: "button",
      class: "top-seg-btn",
      "data-mode-btn": "strict",
      "aria-pressed": "true",
      do: ({ on }) => on("click", () => actions.onSetMode("strict")),
    },
    "Strict",
  );
  const partialModeBtn = lmn(
    "button",
    {
      type: "button",
      class: "top-seg-btn",
      "data-mode-btn": "partial",
      "aria-pressed": "false",
      do: ({ on }) => on("click", () => actions.onSetMode("partial")),
    },
    "Partial",
  );

  const cliGroup = lmn("div", { class: "opt-group cli-pop-group", hidden: "hidden" }, []);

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
        lmn("div", { class: "section-label" }, "CONVERT & EXPORT"),
        lmn("div", { class: "convert-row" }, [
          lmn("div", { class: "oas-seg", role: "group", "aria-label": "Export OpenAPI target" }, [
            lmn("span", { class: "oas-seg-prefix mono" }, "OAS"),
            oas31Btn,
            oas32Btn,
          ]),
          exportBtn,
        ]),
        cliGroup,
      ]),
      lmn("div", { class: "opt-group" }, [
        lmn("div", { class: "section-label" }, "TOOLS"),
        lmn("div", { class: "pop-actions" }, [
          lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn sm",
              title: "Compare active spec against another version (OP_DIFF)",
              do: ({ on }) =>
                on("click", () => {
                  store.moreOpen = false;
                  actions.onOpenDiff();
                }),
            },
            [icon("diff", 14), " Semantic Diff"],
          ),
          lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn sm is-danger-hover",
              do: ({ on }) =>
                on("click", () => {
                  store.moreOpen = false;
                  dirInput.click();
                }),
            },
            [icon("upload", 14), " Open Folder…"],
          ),
        ]),
      ]),
      lmn("details", { class: "pop-details" }, [
        lmn("summary", { class: "section-label pop-summary" }, [
          icon("chevronRight", 12),
          "REMOTE URL FETCH (OPT-IN)",
        ]),
        lmn("div", { class: "opt-group pop-details-body" }, [
          urlInput,
          proxyInput,
          lmn("span", { class: "hint-line" }, "Target URL is URI-encoded and appended to prefix."),
          lmn("label", { class: "check-row", for: "apic-allow-http" }, [
            allowHttpCheck,
            "Allow remote HTTP fetch",
          ]),
          lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn sm is-danger-hover",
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
      ]),
      lmn("div", { class: "opt-group" }, [
        lmn("div", { class: "section-label" }, "WORKSPACE & COMPILER"),
        lmn("div", { class: "convert-row" }, [
          lmn("div", { class: "oas-seg", role: "group", "aria-label": "Compiler mode" }, [
            lmn("span", { class: "oas-seg-prefix mono" }, "MODE"),
            strictModeBtn,
            partialModeBtn,
          ]),
        ]),
        lmn("label", { class: "check-row", for: "apic-opfs-persist" }, [
          opfsCheck,
          "Persist uploaded files in OPFS",
        ]),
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
            [icon("trash", 14), " Clear Workspace"],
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
            [icon("refresh", 14), " Recycle WASM"],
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

    const is31 = store.target === "3.1";
    oas31Btn.classList.toggle("is-active", is31);
    oas31Btn.setAttribute("aria-pressed", String(is31));
    oas32Btn.classList.toggle("is-active", !is31);
    oas32Btn.setAttribute("aria-pressed", String(!is31));
    exportBtn.disabled = !store.hasSpec;

    const isStrict = store.mode === "strict";
    strictModeBtn.classList.toggle("is-active", isStrict);
    strictModeBtn.setAttribute("aria-pressed", String(isStrict));
    partialModeBtn.classList.toggle("is-active", !isStrict);
    partialModeBtn.setAttribute("aria-pressed", String(!isStrict));

    if (store.cli) {
      const convertCmd = store.cli.convert.replace(/-to\s+\S+/, `-to openapi@${store.target}`);
      cliGroup.hidden = false;
      cliGroup.replaceChildren(
        lmn("div", { class: "section-label with-ico" }, [
          icon("terminal", 13),
          " EQUIVALENT APIC CLI",
        ]),
        lmn("div", { class: "cli-line" }, [
          lmn("code", { class: "mono" }, convertCmd),
          lmn(
            "button",
            {
              type: "button",
              class: "ghost-btn xs",
              "aria-label": "Copy apic convert command",
              do: ({ on }) => on("click", () => copyCli(convertCmd)),
            },
            icon("copy", 13),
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
            icon("copy", 13),
          ),
        ]),
      );
    } else {
      cliGroup.hidden = true;
      cliGroup.replaceChildren();
    }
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
