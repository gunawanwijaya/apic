package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDocsSyncWriteCheckAndErrors(t *testing.T) {
	dir := t.TempDir()
	manifest := strings.Join([]string{
		`{"kind":"meta","root":".","initial":"dev"}`,
		`{"kind":"fact","id":"budget_direct_deps","default":0,"desc":"deps"}`,
		`{"kind":"fact","id":"budget_loc_max","default":450,"desc":"loc"}`,
		`{"kind":"fact","id":"budget_min_file_cov","default":80,"desc":"file cov"}`,
		`{"kind":"fact","id":"budget_min_total_cov","default":85,"desc":"total cov"}`,
		`{"kind":"fact","id":"budget_wasm_raw_bytes","default":6815744,"desc":"raw wasm"}`,
		`{"kind":"fact","id":"budget_wasm_gzip_bytes","default":1887437,"desc":"gz wasm"}`,
		`{"kind":"fact","id":"budget_web_shell_bytes","default":294912,"desc":"shell"}`,
		`{"kind":"fact","id":"budget_custom_item","default":"strict","desc":"custom budget"}`,
		`{"kind":"gate","id":"x00.tool_build","desc":"build tool"}`,
		`{"kind":"tool","id":"x03.web_size","needs":["x00.tool_build"],"desc":"web size"}`,
		`{"kind":"edge","id":"edge.pre_commit","gates":["x00.tool_build"],"desc":"pre-commit"}`,
		`{"kind":"decision","id":"adr.001","title":"Title","reason":"Reason","ts":"2026-12-21"}`,
		"",
	}, "\n")
	if err := os.WriteFile(filepath.Join(dir, ".exert.jsonl"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"README.md":            "# README\n<!-- README.md -->\nstale\n<!-- /README.md -->\n",
		"QUALITY.md":           "# QUALITY\n<!-- QUALITY.md -->\nstale\n<!-- /QUALITY.md -->\n",
		"docs/architecture.md": "# Arch\n<!-- architecture.md -->\nstale\n<!-- /architecture.md -->\n",
		"docs/inspector.md":    "# Insp\n<!-- inspector.md -->\nstale\n<!-- /inspector.md -->\n",
	}
	for rel, content := range files {
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var out, errOut bytes.Buffer
	e := &env{dir: dir, stdout: &out, stderr: &errOut}

	if code := e.run([]string{"docs", "-badflag"}); code != 2 {
		t.Fatalf("expected exit 2 on bad flag, got %d", code)
	}
	if code := e.run([]string{"docs", "-check"}); code != 1 || !strings.Contains(errOut.String(), "out of sync") {
		t.Fatalf("expected drift failure before write: code=%d stderr=%q", code, errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := e.run([]string{"docs", "-write"}); code != 0 {
		t.Fatalf("docs -write failed: code=%d stderr=%q", code, errOut.String())
	}
	if code := e.run([]string{"docs", "-check"}); code != 0 {
		t.Fatalf("docs -check failed after write: code=%d stderr=%q", code, errOut.String())
	}
	// Idempotent second write hits unchanged branch
	if code := e.run([]string{"docs", "-write"}); code != 0 {
		t.Fatalf("second docs -write failed: code=%d", code)
	}

	qRaw, _ := os.ReadFile(filepath.Join(dir, "QUALITY.md"))
	if !strings.Contains(string(qRaw), "294,912 B") || !strings.Contains(string(qRaw), "288 KiB") || !strings.Contains(string(qRaw), "budget_custom_item") {
		t.Fatalf("unexpected QUALITY.md content:\n%s", qRaw)
	}
	if formatBinaryBytes(512) != "512 B" || formatBinaryBytes(1536) != "1.5 KiB" || formatCommaInt(12) != "12" {
		t.Fatal("unexpected byte/int formatting")
	}

	// Missing closing marker, missing opening marker, missing doc, corrupt manifest
	_ = os.WriteFile(filepath.Join(dir, "README.md"), []byte("<!-- README.md -->\nno close\n"), 0o600)
	if code := e.run([]string{"docs", "-check"}); code != 1 {
		t.Fatalf("expected failure on missing closing marker, got %d", code)
	}
	_ = os.WriteFile(filepath.Join(dir, "README.md"), []byte("no markers\n"), 0o600)
	if code := e.run([]string{"docs", "-check"}); code != 1 {
		t.Fatalf("expected failure on missing opening marker, got %d", code)
	}
	_ = os.Remove(filepath.Join(dir, "README.md"))
	if code := e.run([]string{"docs", "-check"}); code != 1 {
		t.Fatalf("expected failure on missing file, got %d", code)
	}
	_ = os.WriteFile(filepath.Join(dir, ".exert.jsonl"), []byte("{not-json\n"), 0o600)
	if code := e.run([]string{"docs", "-check"}); code != 1 {
		t.Fatalf("expected failure on corrupt .exert.jsonl, got %d", code)
	}
	_ = os.Remove(filepath.Join(dir, ".exert.jsonl"))
	if code := e.run([]string{"docs", "-check"}); code != 1 {
		t.Fatalf("expected failure on missing .exert.jsonl, got %d", code)
	}
}

func TestRunX02PurityGate(t *testing.T) {
	dir, goroot := writeSampleRepo(t)
	e, r, out, errOut := newTestEnv(dir, goroot)
	listKey := "env GOOS=wasip1 GOARCH=wasm go list -f {{range .Deps}}{{.}}\n{{end}} ./cmd/apic"

	r.outputs[listKey] = struct {
		out, errOut []byte
		err         error
	}{out: []byte("encoding/json\nnet/url\ngithub.com/gunawanwijaya/apic/internal/wasm\n")}
	if code := e.run([]string{"x02"}); code != 0 || !strings.Contains(out.String(), "pure") {
		t.Fatalf("expected clean wasm graph to pass: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	r.outputs[listKey] = struct {
		out, errOut []byte
		err         error
	}{out: []byte("go/format\ngithub.com/gunawanwijaya/apic/internal/termui\ngithub.com/gunawanwijaya/apic/internal/backend/golang\n")}
	if code := e.run([]string{"x02"}); code != 1 {
		t.Fatalf("expected polluted wasm graph to fail, got %d", code)
	}
	for _, want := range []string{"go/format", "internal/termui", "internal/backend/golang"} {
		if !strings.Contains(errOut.String(), want) {
			t.Fatalf("expected stderr to report %q, got %q", want, errOut.String())
		}
	}
}
