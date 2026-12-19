package main

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestX06PinnedActions(t *testing.T) {
	dir, goroot := writeSampleRepo(t)
	wfDir := filepath.Join(dir, ".github", "workflows")
	if err := os.MkdirAll(wfDir, 0o750); err != nil {
		t.Fatal(err)
	}
	good := "jobs:\n  a:\n    steps:\n      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1\n      - uses: ./local-action\n      - uses: docker://alpine:3.20\n"
	if err := os.WriteFile(filepath.Join(wfDir, "ci.yml"), []byte(good), 0o600); err != nil {
		t.Fatal(err)
	}
	e, _, out, errBuf := newTestEnv(dir, goroot)
	if code := e.run([]string{"x06"}); code != 0 || !strings.Contains(out.String(), "pinned") {
		t.Fatalf("x06 expected pass: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	bad := "jobs:\n  a:\n    steps:\n      - uses: actions/setup-go@v6\n"
	if err := os.WriteFile(filepath.Join(wfDir, "bad.yaml"), []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	errBuf.Reset()
	if code := e.run([]string{"x06"}); code != 1 || !strings.Contains(errBuf.String(), "unpinned action") {
		t.Fatalf("x06 expected fail on unpinned: code=%d err=%q", code, errBuf.String())
	}
}

func TestX07CleanRootAndCanon(t *testing.T) {
	dir := t.TempDir()
	goroot := filepath.Join(dir, ".cache", "fake-goroot")
	if err := os.WriteFile(filepath.Join(dir, ".exert.jsonl"), []byte("{\"kind\":\"meta\",\"root\":\".\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e, _, out, errBuf := newTestEnv(dir, goroot)
	if code := e.run([]string{"x07"}); code != 0 || !strings.Contains(out.String(), "clean root") {
		t.Fatalf("x07 expected pass: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	// Clutter + blank/invalid JSON lines
	if err := os.WriteFile(filepath.Join(dir, "mise.toml"), []byte("[tools]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".exert.jsonl"), []byte("{\"kind\":\"meta\"}\n\n{bad\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	errBuf.Reset()
	if code := e.run([]string{"x07"}); code != 1 || !strings.Contains(errBuf.String(), "mise.toml") || !strings.Contains(errBuf.String(), "blank line") || !strings.Contains(errBuf.String(), "invalid JSON") {
		t.Fatalf("x07 expected fail on clutter/canon: code=%d err=%q", code, errBuf.String())
	}
}

func TestExamplesAndCorpusGates(t *testing.T) {
	dir, goroot := writeSampleRepo(t)
	e, r, out, errBuf := newTestEnv(dir, goroot)

	if code := e.run([]string{"examples"}); code != 0 || !strings.Contains(out.String(), "passed") {
		t.Fatalf("examples expected pass: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	// Pre-seed ICCP zip in cache so stubbed corpus all/iccp exercises extraction & commands
	cacheDir := filepath.Join(dir, ".cache", "corpus")
	_ = os.MkdirAll(cacheDir, 0o750)
	writeTestZip(t, filepath.Join(cacheDir, "ICCP_WSDL_XSD.zip"), map[string]string{
		"ICCP_WSDL_XSD/Feb24_ICCP_WSDL-XSD/PurchaseControl.wsdl":       "<definitions/>",
		"ICCP_WSDL_XSD/September26_ICCP_XSD/PurchaseControl2-2026.xsd": "<schema/>",
		"__MACOSX/._junk": "skip",
	})

	// Corpus: single target, telegram, iccp, fetch-only, all, and invalid target
	for _, target := range []string{"petstore", "telegram", "iccp", "all"} {
		out.Reset()
		errBuf.Reset()
		if code := e.run([]string{"corpus", "-keep", target}); code != 0 || !strings.Contains(out.String(), target) {
			t.Fatalf("corpus %s expected pass: code=%d out=%q err=%q", target, code, out.String(), errBuf.String())
		}
	}
	if code := e.run([]string{"corpus", "unknown"}); code != 2 {
		t.Fatalf("corpus unknown expected code 2, got %d", code)
	}

	// Failure propagation
	r.outputs["go vet ./..."] = struct {
		out, errOut []byte
		err         error
	}{err: errors.New("vet failed")}
	if code := e.run([]string{"examples"}); code != 1 {
		t.Fatalf("examples expected fail on vet error, got %d", code)
	}
	if code := e.run([]string{"corpus", "telegram"}); code != 1 {
		t.Fatalf("corpus expected fail on vet error, got %d", code)
	}
}

func TestX02WasmPurity(t *testing.T) {
	dir, goroot := writeSampleRepo(t)
	e, r, out, errBuf := newTestEnv(dir, goroot)
	key := "env GOOS=wasip1 GOARCH=wasm go list -f {{range .Deps}}{{.}}\n{{end}} ./cmd/apic"
	r.outputs[key] = struct {
		out, errOut []byte
		err         error
	}{out: []byte("encoding/json\ngithub.com/gunawanwijaya/apic/internal/openapi\ngithub.com/gunawanwijaya/apic/internal/wasm\n")}
	if code := e.run([]string{"x02"}); code != 0 || !strings.Contains(out.String(), "pure") {
		t.Fatalf("x02 expected pass: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	r.outputs[key] = struct {
		out, errOut []byte
		err         error
	}{out: []byte("net/http\ngithub.com/gunawanwijaya/apic/internal/backend/golang\n")}
	errBuf.Reset()
	if code := e.run([]string{"x02"}); code != 1 || !strings.Contains(errBuf.String(), "net/http") {
		t.Fatalf("x02 expected fail on forbidden dep: code=%d err=%q", code, errBuf.String())
	}
}

func TestX03WasmSize(t *testing.T) {
	dir, goroot := writeSampleRepo(t)
	e, r, out, errBuf := newTestEnv(dir, goroot)

	wasmRel := filepath.Join(".cache", "exert", "bin", "apic.wasm")
	wasmAbs := filepath.Join(dir, wasmRel)
	if err := os.MkdirAll(filepath.Dir(wasmAbs), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wasmAbs, []byte(strings.Repeat("wasm-payload-", 128)), 0o600); err != nil {
		t.Fatal(err)
	}

	if code := e.run([]string{"x03"}); code != 0 || !strings.Contains(out.String(), "apic.wasm ok") {
		t.Fatalf("x03 expected pass: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	errBuf.Reset()
	if code := e.run([]string{"x03", "-max-raw=10"}); code != 1 || !strings.Contains(errBuf.String(), "raw wasm size") {
		t.Fatalf("x03 expected raw budget fail: code=%d err=%q", code, errBuf.String())
	}

	errBuf.Reset()
	if code := e.run([]string{"x03", "-max-gzip=5"}); code != 1 || !strings.Contains(errBuf.String(), "gzip-9 wasm size") {
		t.Fatalf("x03 expected gzip budget fail: code=%d err=%q", code, errBuf.String())
	}

	buildKey := "env GOOS=wasip1 GOARCH=wasm go build -trimpath -ldflags=-s -w -buildmode=c-shared -o " + wasmRel + " ./cmd/apic"
	r.outputs[buildKey] = struct {
		out, errOut []byte
		err         error
	}{err: errors.New("compile error")}
	errBuf.Reset()
	if code := e.run([]string{"x03"}); code != 1 || !strings.Contains(errBuf.String(), "wasm build failed") {
		t.Fatalf("x03 expected build error: code=%d err=%q", code, errBuf.String())
	}
}

func writeTestZip(t *testing.T, dst string, entries map[string]string) {
	t.Helper()
	f, err := os.Create(dst)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestICCPZipSafetyAndFetchOnly(t *testing.T) {
	dir, goroot := writeSampleRepo(t)
	e, _, out, errBuf := newTestEnv(dir, goroot)

	cacheDir := filepath.Join(dir, ".cache", "corpus")
	_ = os.MkdirAll(cacheDir, 0o750)
	goodZip := filepath.Join(cacheDir, "ICCP_WSDL_XSD.zip")
	writeTestZip(t, goodZip, map[string]string{
		"ICCP_WSDL_XSD/Feb24_ICCP_WSDL-XSD/":                      "",
		"ICCP_WSDL_XSD/Feb24_ICCP_WSDL-XSD/PurchaseControl.wsdl":  "<definitions/>",
		"ICCP_WSDL_XSD/September26_ICCP_XSD/PurchaseControl2.xsd": "<schema/>",
	})

	if code := e.run([]string{"corpus", "-fetch-only", "all"}); code != 0 {
		t.Fatalf("corpus -fetch-only failed: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(cacheDir, "ICCP_WSDL_XSD", "Feb24_ICCP_WSDL-XSD", "PurchaseControl.wsdl")); err != nil {
		t.Fatalf("expected extracted PurchaseControl.wsdl: %v", err)
	}

	// Re-running without -refresh hits sentinel cache cleanly
	if code := e.run([]string{"corpus", "-fetch-only", "iccp"}); code != 0 {
		t.Fatalf("cached corpus -fetch-only iccp failed: code=%d err=%q", code, errBuf.String())
	}

	// Zip-slip rejection (relative traversal and leading slash)
	for _, badEntry := range []string{"../evil.txt", "/etc/passwd"} {
		badZip := filepath.Join(t.TempDir(), "bad.zip")
		writeTestZip(t, badZip, map[string]string{badEntry: "nope"})
		if err := extractZipSafe(badZip, filepath.Join(t.TempDir(), "out")); err == nil || !strings.Contains(err.Error(), "escapes destination") {
			t.Fatalf("entry %q expected zip-slip rejection, got %v", badEntry, err)
		}
	}
	if err := extractZipSafe(filepath.Join(t.TempDir(), "missing.zip"), t.TempDir()); err == nil {
		t.Fatal("expected error for missing zip")
	}
}

func TestICCPCorpusRefreshAndErrors(t *testing.T) {
	dir, goroot := writeSampleRepo(t)
	e, r, _, _ := newTestEnv(dir, goroot)
	ctx := context.Background()

	cacheDir := filepath.Join(dir, ".cache", "corpus")
	workDir := filepath.Join(dir, ".cache", "exert", "tmp", "iccp-test")
	_ = os.MkdirAll(cacheDir, 0o750)
	_ = os.MkdirAll(workDir, 0o750)

	zipPath := filepath.Join(cacheDir, "ICCP_WSDL_XSD.zip")
	extractDir := filepath.Join(cacheDir, "ICCP_WSDL_XSD")
	absExtract, err := filepath.Abs(extractDir)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Refresh curl error
	curlKey := fmt.Sprintf("curl -fsSL %s -o %s", iccpZipURL, zipPath)
	r.outputs[curlKey] = struct {
		out, errOut []byte
		err         error
	}{errOut: []byte("network down"), err: errors.New("exit 1")}
	if err := e.execICCPCorpus(ctx, dir, "apic", "resolver", cacheDir, workDir, true, true); err == nil || !strings.Contains(err.Error(), "fetch") {
		t.Fatalf("expected fetch error, got %v", err)
	}
	delete(r.outputs, curlKey)

	// 2. Corrupt zip triggers extract error
	_ = os.WriteFile(zipPath, []byte("not-a-zip"), 0o600)
	if err := e.execICCPCorpus(ctx, dir, "apic", "resolver", cacheDir, workDir, true, true); err == nil || !strings.Contains(err.Error(), "extract") {
		t.Fatalf("expected extract error on corrupt zip, got %v", err)
	}

	// 3. Valid zip + refresh re-extracts cleanly
	writeTestZip(t, zipPath, map[string]string{
		"ICCP_WSDL_XSD/Feb24_ICCP_WSDL-XSD/PurchaseControl.wsdl":       "<definitions/>",
		"ICCP_WSDL_XSD/September26_ICCP_XSD/PurchaseControl2-2026.xsd": "<schema/>",
	})
	if err := e.execICCPCorpus(ctx, dir, "apic", "resolver", cacheDir, workDir, true, true); err != nil {
		t.Fatalf("expected refresh extract pass, got %v", err)
	}

	// 4. Error propagation on strict convert, partial convert, and generate
	strictKey := fmt.Sprintf(
		"env RESOLVER_ROOT=%s RESOLVER_BASE=Feb24_ICCP_WSDL-XSD apic convert -to openapi@3.2 -in %s -out %s -resolver resolver",
		absExtract,
		filepath.Join(absExtract, "Feb24_ICCP_WSDL-XSD", "PurchaseControl.wsdl"),
		filepath.Join(workDir, "iccp", "PurchaseControl.wsdl.json"),
	)
	r.outputs[strictKey] = struct {
		out, errOut []byte
		err         error
	}{err: errors.New("strict fail")}
	if err := e.execICCPCorpus(ctx, dir, "apic", "resolver", cacheDir, workDir, false, false); err == nil || !strings.Contains(err.Error(), "strict convert") {
		t.Fatalf("expected strict convert error, got %v", err)
	}
	delete(r.outputs, strictKey)

	partialKey := fmt.Sprintf(
		"apic convert -to openapi@3.2 -partial -in %s -out %s -graph %s",
		filepath.Join(absExtract, "September26_ICCP_XSD", "PurchaseControl2-2026.xsd"),
		filepath.Join(workDir, "iccp", "sep26.partial.json"),
		filepath.Join(workDir, "iccp", "sep26.dag.json"),
	)
	r.outputs[partialKey] = struct {
		out, errOut []byte
		err         error
	}{err: errors.New("partial fail")}
	if err := e.execICCPCorpus(ctx, dir, "apic", "resolver", cacheDir, workDir, false, false); err == nil || !strings.Contains(err.Error(), "partial convert") {
		t.Fatalf("expected partial convert error, got %v", err)
	}
	delete(r.outputs, partialKey)

	genKey := fmt.Sprintf(
		"apic generate -in %s -out %s -pkg sep26 -components none",
		filepath.Join(workDir, "iccp", "sep26.partial.json"),
		filepath.Join(workDir, "iccp", "sep26", "models_gen.go"),
	)
	r.outputs[genKey] = struct {
		out, errOut []byte
		err         error
	}{err: errors.New("gen fail")}
	if err := e.execICCPCorpus(ctx, dir, "apic", "resolver", cacheDir, workDir, false, false); err == nil || !strings.Contains(err.Error(), "generate sep26") {
		t.Fatalf("expected generate sep26 error, got %v", err)
	}
}
