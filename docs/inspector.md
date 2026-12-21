# apic Inspector

Static 3-column browser workbench built with `lmnop` + `esbuild` under `web/inspector/`, backed by `apic.wasm` streamed separately via a `callId`-keyed Web Worker (`web/src/`).

## Build, Subpath Serving & CSP

```bash
make web-build   # bundle shell into .cache/exert/bundle/inspector/ (enforces budget_web_shell_bytes)
make web-dist    # build apic.wasm + colocated dist into .cache/exert/dist/inspector/
make web-serve   # serve at [http://127.0.0.1:8080/inspector/](http://127.0.0.1:8080/inspector/) (WEB_PORT / WEB_BASE overrides)
make web-cdp     # fail-closed headless Chromium CDP regression suite (7 checks)
```

<!-- inspector.md -->
- **Shell budget (`budget_web_shell_bytes`):** `<= 294,912 B` (`288 KiB`) for self-contained `inspector.min.html` (inlined CSS, UI JS, and `Blob` Worker), excluding `apic.wasm`.
- **WASM reactor budgets (`budget_wasm_raw_bytes` / `budget_wasm_gzip_bytes`):** `<= 6,815,744 B` (`6.5 MiB`) raw, `<= 1,887,437 B` (`1.8 MiB`) gzip-9.
<!-- /inspector.md -->

* **Release artifacts:** Two flat drop-in files — self-contained `inspector.min.html` (inlined CSS, UI JS, and `Blob` Worker; zero `.js`/`.css` sidecars) and `apic.wasm`.
* **CSP (`inspector.min.html`):** `build.mjs` computes a SHA-256 digest of the inlined module script and emits `script-src 'sha256-<base64>' 'wasm-unsafe-eval'; worker-src 'self' blob:;` alongside `default-src 'none'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self' https: http:; base-uri 'none'; form-action 'none'; object-src 'none';`.

## Persistence & Navigation

* **OPFS default-ON:** Loaded spec files, active entry selection, and workspace state persist across reloads; **Clear Workspace** wipes both RAM and OPFS state.
* **Explorer & Contract:** Keyboard navigation (`ArrowUp`/`ArrowDown`/`ArrowRight`) from body after load, wrapped `<code>` chips for `enum`/`const` values, inline Markdown descriptions, and `EXAMPLE PAYLOAD` rendering for JSON/XML media types.
* **Resolver recovery:** Supports `need`/`resume` DAG inspection (deduplicating `ref:` prefixes) with recovery actions and bad-zip rejection.
* **Branding:** Borderless CVD-friendly prism mark (`assets/apic.svg`, orange-red `#e85d22` / blue `#1d9bf0` / teal-green `#00a878` order separating red and green prongs). The inline topbar SVG uses `currentColor` (`--fg`) to stay synced with the 3-state Light/Dark/System theme toggle; the inline data-URI favicon follows `prefers-color-scheme`.

## Sample Synthesis & Validation (`web/inspector/src/worker/`)

* **XML & JSON synthesis (`arena.js`):**
  * Recursively builds XML stubs (attributes, `nodeType: "text"` values, scalar `allOf` unwrapping, nested `allOf`+`oneOf` merging).
  * Prioritizes `required` keys ahead of property caps (`24` XML children / `32` JSON keys).
  * Clamps fallback strings to `maxLength`, pads bounded `minLength` (capped at `32`), and synthesizes `"0"`-filled samples for simple digit patterns (`[0-9]|\d` with `{n}`, `+`, or `*`). Custom regexes remain `"string"`.
* **Span-tracked validation (`validate.js`):**
  * Validates JSON and XML payloads against OpenAPI `3.2.1` schemas with byte/char spans for backdrop squiggles.
  * Shares `knownKeys` across sibling `allOf` and union branches to suppress false-positive `Unknown field` warnings while preserving genuine typo warnings and `oneOf` errors.
* **Editor & snippets (`composer.js`, `highlight.js`, `styles.css`):**
  * Clicking a diagnostic card focuses the textarea, selects the offending span, walks `payloadBackdrop` text nodes via `Range` to scroll soft-wrapped lines into view, and calls `scrollIntoView({ block: "nearest" })`.
  * Diagnostic cards wrap long paths and regex messages (`overflow-wrap: anywhere`, `min-width: 0`).
  * `.code-pre` boxes (`EXAMPLE PAYLOAD`, `HTTP`, `CURL`, `FETCH`) use native CSS `resize: vertical`.
  * Embedded XML/JSON payloads are syntax-highlighted consistently across `HTTP`, `CURL` (`--data-raw '...'`), and `FETCH` (`` body: `...` ``).
