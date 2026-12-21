package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type exertRow struct {
	Kind    string          `json:"kind"`
	ID      string          `json:"id"`
	Default json.RawMessage `json:"default"`
	Desc    string          `json:"desc"`
	Needs   []string        `json:"needs"`
	Gates   []string        `json:"gates"`
	Title   string          `json:"title"`
	Reason  string          `json:"reason"`
	TS      string          `json:"ts"`
}

type exertManifest struct {
	facts     map[string]string
	budgets   []exertRow
	gates     []exertRow
	tools     []exertRow
	edges     []exertRow
	decisions []exertRow
}

var budgetMeta = map[string][2]string{
	"budget_direct_deps":     {"Go direct dependencies (`go.mod`)", "`x01.deps_and_loc`"},
	"budget_loc_max":         {"Source/template file LOC (non-test)", "`x01.deps_and_loc`, `x01.loc_report`"},
	"budget_min_file_cov":    {"Statement coverage per file (`-race`)", "`x04.cov`"},
	"budget_min_total_cov":   {"Statement coverage overall (`-race`)", "`x04.cov`"},
	"budget_wasm_raw_bytes":  {"`apic.wasm` raw size", "`x03.wasm_size`"},
	"budget_wasm_gzip_bytes": {"`apic.wasm` gzip-9 size", "`x03.wasm_size`"},
	"budget_web_shell_bytes": {"Self-contained `inspector.min.html` shell", "`x03.web_size`, `x03.web_dist`"},
}

func (e *env) runDocs(args []string) int {
	fs := flag.NewFlagSet("docs", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opts := bindOutputFlags(fs, e.dir)
	write := fs.Bool("write", false, "Rewrite synced <!-- file.md --> blocks in place")
	check := fs.Bool("check", false, "Fail if any synced <!-- file.md --> block is out of date")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if !*write {
		*check = true
	}

	m, err := loadExertManifest(filepath.Join(opts.dir, ".exert.jsonl"))
	if err != nil {
		fmt.Fprintf(e.stderr, "docs: %v\n", err)
		return 1
	}

	targets := []struct {
		rel  string
		body string
	}{
		{rel: "README.md", body: renderReadmeSync(m)},
		{rel: "QUALITY.md", body: renderQualitySync(m)},
		{rel: filepath.Join("docs", "architecture.md"), body: renderArchSync(m)},
		{rel: filepath.Join("docs", "inspector.md"), body: renderInspectorSync(m)},
	}

	var drifted []string
	for _, t := range targets {
		full := filepath.Join(opts.dir, t.rel)
		raw, err := os.ReadFile(full)
		if err != nil {
			fmt.Fprintf(e.stderr, "docs: read %s: %v\n", t.rel, err)
			return 1
		}
		updated, err := replaceDocMarker(string(raw), filepath.Base(t.rel), t.body)
		if err != nil {
			fmt.Fprintf(e.stderr, "docs: %s: %v\n", t.rel, err)
			return 1
		}
		if updated == string(raw) {
			continue
		}
		if *write {
			if err := os.WriteFile(full, []byte(updated), 0o644); err != nil {
				fmt.Fprintf(e.stderr, "docs: write %s: %v\n", t.rel, err)
				return 1
			}
			fmt.Fprintf(e.stdout, "docs: updated %s\n", filepath.ToSlash(t.rel))
		} else {
			drifted = append(drifted, filepath.ToSlash(t.rel))
		}
	}

	if *check && len(drifted) > 0 {
		fmt.Fprintf(e.stderr, "docs: out of sync with .exert.jsonl: %s (run 'make docs-sync')\n", strings.Join(drifted, ", "))
		return 1
	}
	fmt.Fprintf(e.stdout, "docs: %d file(s) synced with .exert.jsonl\n", len(targets))
	return 0
}

func loadExertManifest(path string) (*exertManifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := &exertManifest{facts: make(map[string]string)}
	for i, line := range strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n") {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		var row exertRow
		if err := json.Unmarshal([]byte(s), &row); err != nil {
			return nil, fmt.Errorf(".exert.jsonl:%d: %w", i+1, err)
		}
		switch row.Kind {
		case "fact":
			m.facts[row.ID] = strings.Trim(strings.TrimSpace(string(row.Default)), `"`)
			if strings.HasPrefix(row.ID, "budget_") {
				m.budgets = append(m.budgets, row)
			}
		case "gate":
			m.gates = append(m.gates, row)
		case "tool":
			m.tools = append(m.tools, row)
		case "edge":
			m.edges = append(m.edges, row)
		case "decision":
			m.decisions = append(m.decisions, row)
		}
	}
	return m, nil
}

func replaceDocMarker(src, markerName, body string) (string, error) {
	openTag := "<!-- " + markerName + " -->"
	closeTag := "<!-- /" + markerName + " -->"
	i := strings.Index(src, openTag)
	if i < 0 {
		return "", fmt.Errorf("missing opening marker %s", openTag)
	}
	j := strings.Index(src[i+len(openTag):], closeTag)
	if j < 0 {
		return "", fmt.Errorf("missing closing marker %s", closeTag)
	}
	j += i + len(openTag)
	return src[:i+len(openTag)] + "\n" + strings.TrimSpace(body) + "\n" + src[j:], nil
}

func (m *exertManifest) intFact(id string) int64 {
	v, _ := strconv.ParseInt(m.facts[id], 10, 64)
	return v
}

func formatBudgetValue(id, raw string) string {
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return "`" + raw + "`"
	}
	switch {
	case strings.HasSuffix(id, "_bytes"):
		return fmt.Sprintf("`<= %s B` (`%s`)", formatCommaInt(n), formatBinaryBytes(n))
	case strings.HasSuffix(id, "_cov"):
		return fmt.Sprintf("`>= %d%%`", n)
	case id == "budget_direct_deps":
		return fmt.Sprintf("`%d`", n)
	default:
		return fmt.Sprintf("`<= %s`", formatCommaInt(n))
	}
}

func formatBinaryBytes(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	case n >= 1<<10 && n%1024 == 0:
		return fmt.Sprintf("%d KiB", n/1024)
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func formatCommaInt(n int64) string {
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
	}
	for i := rem; i < len(s); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func renderReadmeSync(m *exertManifest) string {
	return fmt.Sprintf(
		"Enforced directly from `.exert.jsonl` (`%d` gates, `%d` tools, `%d` edges): `%d` direct Go deps, `<= %s` LOC/file, `>= %s%%` file / `>= %s%%` total `-race` coverage, `<= %s` raw / `<= %s` gzip-9 `apic.wasm`, `<= %s` Inspector shell, and **6** upstream corpora (`petstore`, `stripe`, `github`, `openai`, `telegram`, `iccp`). See [`QUALITY.md`](QUALITY.md) for the full contract.",
		len(m.gates), len(m.tools), len(m.edges),
		m.intFact("budget_direct_deps"),
		formatCommaInt(m.intFact("budget_loc_max")),
		m.facts["budget_min_file_cov"],
		m.facts["budget_min_total_cov"],
		formatBinaryBytes(m.intFact("budget_wasm_raw_bytes")),
		formatBinaryBytes(m.intFact("budget_wasm_gzip_bytes")),
		formatBinaryBytes(m.intFact("budget_web_shell_bytes")),
	)
}

func renderQualitySync(m *exertManifest) string {
	var b strings.Builder
	b.WriteString("## Hard Budgets (`.exert.jsonl`)\n\n")
	b.WriteString("| Fact ID | Budget | Ceiling | Enforced By |\n")
	b.WriteString("| :--- | :--- | ---: | :--- |\n")
	for _, r := range m.budgets {
		meta := budgetMeta[r.ID]
		label := meta[0]
		if label == "" {
			label = r.Desc
		}
		enforcer := meta[1]
		if enforcer == "" {
			enforcer = "`.exert.jsonl`"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n", r.ID, label, formatBudgetValue(r.ID, m.facts[r.ID]), enforcer)
	}
	b.WriteString("\n## Exert Catalog (`.exert.jsonl`)\n\n")
	b.WriteString("| ID | Kind | Needs / Gates | Description |\n")
	b.WriteString("| :--- | :--- | :--- | :--- |\n")
	writeRows := func(rows []exertRow) {
		for _, r := range rows {
			deps := r.Needs
			if r.Kind == "edge" {
				deps = r.Gates
			}
			depStr := "-"
			if len(deps) > 0 {
				quoted := make([]string, len(deps))
				for i, d := range deps {
					quoted[i] = "`" + d + "`"
				}
				depStr = strings.Join(quoted, ", ")
			}
			fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s |\n", r.ID, r.Kind, depStr, r.Desc)
		}
	}
	writeRows(m.gates)
	writeRows(m.tools)
	writeRows(m.edges)
	return b.String()
}

func renderArchSync(m *exertManifest) string {
	var b strings.Builder
	b.WriteString("## Decisions (`.exert.jsonl`)\n\n")
	b.WriteString("| ID | Date | Decision | Rationale |\n")
	b.WriteString("| :--- | :--- | :--- | :--- |\n")
	for _, d := range m.decisions {
		fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s |\n", d.ID, d.TS, d.Title, d.Reason)
	}
	return b.String()
}

func renderInspectorSync(m *exertManifest) string {
	shell := m.intFact("budget_web_shell_bytes")
	raw := m.intFact("budget_wasm_raw_bytes")
	gz := m.intFact("budget_wasm_gzip_bytes")
	return fmt.Sprintf(
		"- **Shell budget (`budget_web_shell_bytes`):** `<= %s B` (`%s`) for self-contained `inspector.min.html` (inlined CSS, UI JS, and `Blob` Worker), excluding `apic.wasm`.\n"+
			"- **WASM reactor budgets (`budget_wasm_raw_bytes` / `budget_wasm_gzip_bytes`):** `<= %s B` (`%s`) raw, `<= %s B` (`%s`) gzip-9.",
		formatCommaInt(shell), formatBinaryBytes(shell),
		formatCommaInt(raw), formatBinaryBytes(raw),
		formatCommaInt(gz), formatBinaryBytes(gz),
	)
}
