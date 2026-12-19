package main

import (
	"errors"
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

	// Corpus: single target, telegram, all, and invalid target
	for _, target := range []string{"petstore", "telegram", "all"} {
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
