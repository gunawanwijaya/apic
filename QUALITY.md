# apic Quality Contract

Single source of truth for hard ceilings, verification gates, corpus targets, and open items. All numeric budgets live solely in `.exert.jsonl` (`budget_*` facts) and are bound into every gate via whole-token `$id` substitution. Run `make docs-sync` after editing `.exert.jsonl`.

<!-- QUALITY.md -->
## Hard Budgets (`.exert.jsonl`)

| Fact ID | Budget | Ceiling | Enforced By |
| :--- | :--- | ---: | :--- |
| `budget_direct_deps` | Go direct dependencies (`go.mod`) | `0` | `x01.deps_and_loc` |
| `budget_loc_max` | Source/template file LOC (non-test) | `<= 450` | `x01.deps_and_loc`, `x01.loc_report` |
| `budget_min_file_cov` | Statement coverage per file (`-race`) | `>= 80%` | `x04.cov` |
| `budget_min_total_cov` | Statement coverage overall (`-race`) | `>= 85%` | `x04.cov` |
| `budget_wasm_raw_bytes` | `apic.wasm` raw size | `<= 6,815,744 B` (`6.5 MiB`) | `x03.wasm_size` |
| `budget_wasm_gzip_bytes` | `apic.wasm` gzip-9 size | `<= 1,887,437 B` (`1.8 MiB`) | `x03.wasm_size` |
| `budget_web_shell_bytes` | Self-contained `inspector.min.html` shell | `<= 294,912 B` (`288 KiB`) | `x03.web_size`, `x03.web_dist` |

## Exert Catalog (`.exert.jsonl`)

| ID | Kind | Needs / Gates | Description |
| :--- | :--- | :--- | :--- |
| `x00.tool_build` | `gate` | - | Build internal/exert repository gate helper |
| `x01.deps_and_loc` | `gate` | `x00.tool_build` | Verify zero direct deps, go.mod tidy, strict Go version, gofmt, and LOC ceiling |
| `x02.wasm_purity` | `gate` | `x00.tool_build`, `x01.deps_and_loc` | Verify apic wasip1 reactor excludes codegen (backend/*, go/*, template), termui/CLI (termui, flag, slog), net/http, os/exec, and internal/exert |
| `x04.unit_race` | `gate` | - | Run full Go race test suite with shuffled order across cmd, internal, and examples/hew |
| `x04.web_unit` | `gate` | - | Run zero-build ESM SDK, precision, resolver, partial-mode, and Inspector worker unit tests |
| `x05.vet_and_lint` | `gate` | `x00.tool_build`, `x01.deps_and_loc` | Run go vet and golangci-lint v2 |
| `x05.web_lint_tsc` | `gate` | - | Biome --error-on-warnings and strict tsc check across web/src, web/inspector, and web/tests |
| `x06.pinned_actions` | `gate` | `x00.tool_build` | Verify all GitHub Actions workflow uses are pinned by 40-char commit SHA |
| `x07.clean_root` | `gate` | `x00.tool_build` | Forbid root clutter, retired files, and blank lines or invalid JSON in .exert.jsonl |
| `x07.docs_sync` | `gate` | `x00.tool_build` | Verify README.md, QUALITY.md, and docs/*.md marker blocks match .exert.jsonl |
| `x01.loc_report` | `tool` | `x00.tool_build` | Print non-test LOC leaderboard and enforce budget_loc_max |
| `x03.wasm_size` | `tool` | `x00.tool_build`, `x01.deps_and_loc`, `x02.wasm_purity` | Build apic.wasm (wasip1 reactor) and enforce raw and gzip-9 size budgets |
| `x03.web_size` | `tool` | - | Bundle apic Inspector shell into .cache/exert/bundle/inspector and enforce budget_web_shell_bytes |
| `x03.web_dist` | `tool` | `x03.wasm_size` | Build colocated Inspector + apic.wasm dist into .cache/exert/dist/inspector under budget_web_shell_bytes |
| `x04.cov` | `tool` | `x00.tool_build`, `x01.deps_and_loc` | Enforce per-file and total Go statement coverage budgets under -race |
| `x04.examples` | `tool` | `x00.tool_build`, `x01.deps_and_loc` | Verify offline examples/rest-openapi generation, vet, and race tests |
| `x04.wasm_node` | `tool` | `x03.wasm_size` | Run Node.js ABI v2 smoke, need/resume, diff, and corpus benchmark against apic.wasm |
| `x04.web_cdp` | `tool` | `x03.wasm_size`, `x03.web_size` | Run fail-closed headless Chromium CDP test for desktop sash, BigInt validation, DAG heal, OPFS restore, and mobile stack |
| `x04.fuzz` | `tool` | `x00.tool_build`, `x01.deps_and_loc` | Run short Go fuzz smoke suite across yaml, wsdl, openapi, and golang backend |
| `x04.corpus` | `tool` | `x00.tool_build`, `x01.deps_and_loc` | Run real-world upstream API corpus gauntlet (petstore, stripe, github, openai, telegram, iccp) |
| `x05.stats` | `tool` | `x00.tool_build` | Run LOC and coverage leaderboards against .exert.jsonl ceilings |
| `x07.docs_write` | `tool` | `x00.tool_build` | Sync README.md, QUALITY.md, and docs/*.md marker blocks from .exert.jsonl |
| `edge.fast_verify` | `edge` | `x00.tool_build`, `x01.deps_and_loc`, `x02.wasm_purity`, `x05.vet_and_lint`, `x05.web_lint_tsc`, `x06.pinned_actions`, `x07.clean_root`, `x07.docs_sync` | Fast local inner-loop verification |
| `edge.pre_commit` | `edge` | `x00.tool_build`, `x01.deps_and_loc`, `x02.wasm_purity`, `x04.unit_race`, `x04.web_unit`, `x05.vet_and_lint`, `x05.web_lint_tsc`, `x06.pinned_actions`, `x07.clean_root`, `x07.docs_sync` | Full pre-commit Go + WASM + web + docs gate ladder |
<!-- /QUALITY.md -->

## Gate Execution Matrix

| Gate / Check | `make check` | `make pre-commit` | `make pre-release` | `ci.yml` (`push`/`PR`) | `ci.yml` (`schedule`/`dispatch`) | `release.yml` |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| `exert -n`, `x06.pinned_actions`, `x07.clean_root`, `x07.docs_sync` | yes | yes | yes | `hygiene` (always) | `dispatch` only | gated via `ci-gate` |
| `x01.deps_and_loc` (`0` deps, `tidy`, `gofmt`, `budget_loc_max`) | yes | yes | yes | `lint` + `test` | `dispatch` only | gated via `ci-gate` |
| `x02.wasm_purity` (`wasip1` dep bans + `go vet`) | yes | yes | yes | `lint` + `test` | `dispatch` only | gated via `ci-gate` |
| `x05.vet_and_lint` (`go vet` + `golangci-lint` v2) | yes | yes | yes | `lint` (+ `govulncheck`) | `dispatch` only | gated via `ci-gate` |
| `x05.web_lint_tsc` (Biome `--error-on-warnings` + strict `tsc`) | yes | yes | yes | `test` | `dispatch` only | gated via `ci-gate` |
| `x04.unit_race` (`go test -race -count=1 -shuffle=on ./...`) | - | yes | yes | `test` | `dispatch` only | gated via `ci-gate` |
| `x04.web_unit` (SDK + Inspector worker unit tests) | - | yes | yes | `test` | `dispatch` only | gated via `ci-gate` |
| `x04.cov` (`-race`, `budget_min_file_cov` / `budget_min_total_cov`) | - | - | yes | `test` | `dispatch` only | gated via `ci-gate` |
| `x04.examples` (`examples/rest-openapi` gen/vet/race) | - | - | yes | `test` | `dispatch` only | gated via `ci-gate` |
| `x03.wasm_size` + `x04.wasm_node` (ABI v2 + fixture benchmarks) | - | - | yes | `test` | `dispatch` only | builds wasm |
| `x03.web_size` + `x03.web_dist` + `x04.web_cdp` | - | - | yes | `test` | `dispatch` only | builds inspector |
| `x04.fuzz` (`-time=3s` across discovered `Fuzz*` targets) | - | - | yes | `test` | `dispatch` only | gated via `ci-gate` |
| `x04.corpus` (all 6 upstream corpora) | - | - | yes | - | yes | manual pre-release |
| Cross-compile (`darwin/arm64`, `windows/amd64`, etc.) | - | - | - | `test` | `dispatch` only | 7 targets + wasm |
| CodeQL (`go`, `javascript-typescript`, `actions`) | - | - | - | changed langs | all 3 langs | - |

## Fuzzing & Node WASM Benchmarks

* **`x04.fuzz` (`internal/exert/fuzz.go`):** Automatically discovers `func Fuzz*(f *testing.F)` targets outside `examples/`, dotfiles, `testdata/`, `vendor/`, and `.cache/`, executing `go test -parallel=4 -run=^$ -failfast -fuzz=^<Name>$ -fuzztime=3s`.
* **`x04.wasm_node` (`examples/wasm-node/run.mjs`):** Verifies WASM ABI v2, WASI imports, `need`/`resume`, `diff`, and normalization benchmarks on bundled fixtures (`rest-openapi`, `petstore`, `exert-admin`, `openai`, `stripe`, `github`).

## Upstream Corpus Targets (`make corpus`)

All 6 targets run `convert` -> `generate` -> `go mod init` -> `go vet` -> `go build` (cached under `.cache/corpus/`, temporary builds under `.cache/exert/tmp/corpus/`):

| Target | Upstream Source | Verification Mode |
| :--- | :--- | :--- |
| `petstore` | `https://petstore.swagger.io/v2/swagger.yaml` | `convert -to openapi@3.2` + `generate` |
| `stripe` | `https://raw.githubusercontent.com/stripe/openapi/master/openapi/spec3.yaml` | `convert -to openapi@3.2` + `generate` |
| `github` | `https://raw.githubusercontent.com/github/rest-api-description/main/descriptions/api.github.com/api.github.com.yaml` | `convert -to openapi@3.2` + `generate` |
| `openai` | `https://raw.githubusercontent.com/openai/openai-openapi/manual_spec/openapi.yaml` | `convert -to openapi@3.2` + `generate` |
| `telegram` | `examples/hew` (`hew pull telegram/bot -offline`) | `generate` full + `-components none` contract |
| `iccp` | `https://static.developer.mastercard.com/content/iccp/uploads/ICCP_WSDL_XSD.zip` | Strict `-resolver` on 3 WSDLs + `-partial -graph` on `PurchaseControl2-2026.xsd` + `-components none` |

ICCP zip extraction (`internal/exert/corpus_iccp.go`) enforces bounded reads and path containment: `<= 32 MiB` per file, `<= 128 MiB` total extracted, `<= 512` entries, and `filepath.IsLocal` traversal rejection.

## Security & Static Analysis Policy

* **`.golangci.yml` (v2):** Standard linters plus `bodyclose`, `gosec`, `nilerr`, and `unconvert`. `G107` is scoped strictly to `^examples/(hew|resolver)/`. `G703`/`G704` are scoped to CLI/example/toolchain packages.
* **GitHub Actions (`x06.pinned_actions`):** Every external `uses:` reference in `.github/workflows/*.{yml,yaml}` must be pinned to a 40-character commit SHA.
* **Root Hygiene & Docs Sync (`x07.clean_root`, `x07.docs_sync`):** Rejects unlisted root entries, blank lines or invalid JSON in `.exert.jsonl`, and any drifted `<!-- file.md -->` block across `README.md`, `QUALITY.md`, `docs/architecture.md`, and `docs/inspector.md`.
* **Release Gate (`release.yml`):** Requires valid semver tag format, `origin/main` ancestry, and a completed non-`schedule` `ci.yml` run for the exact commit SHA where `hygiene`, `lint`, and `test` all concluded `success` (not `skipped`). Write permission (`contents: write`) is scoped solely to `publish`; draft releases are published manually.

## Known Open Items

* **Mastercard `PurchaseControl2` custom regex samples:** `dateFormatDDMON` (`TravelDate`) and `TravelTimeType` (`ArrivalTime`/`DepartureTime`) intentionally synthesize `"string"` rather than adding ad-hoc regex templates in `web/inspector/src/worker/arena.js`.
* **Contract pane duplicate pattern text:** Expanded `PanConstraintType` renders `/[0-9]*/` under both the property header and inner `STRING` box (cosmetic).
* **`errcheck` `(*os.File).Close` exclusion:** Kept in `.golangci.yml` pending audit of deferred `f.Close()` calls (e.g., `internal/exert/cover.go:258`).
* **Floating CI tool versions:** `ci.yml` currently uses `golangci-lint-action` `version: latest` and `govulncheck@latest`; pin both to exact verified release versions when next updating CI.
* **Toolchain banner label:** `internal/exert/main.go` prints `rig` in usage/version strings (cosmetic internal helper naming).
* **Deferred CLI/doc checks:** `examples/resolver/` (`sh`, `py`, `go`, `mjs`) parity is verified manually or via `iccp` (`go` resolver), not yet as a standalone `ci.yml` step.
