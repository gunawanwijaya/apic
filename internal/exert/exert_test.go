package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type fakeRunner struct {
	bins    map[string]string
	delayNs atomic.Int64
	outputs map[string]struct {
		out, errOut []byte
		err         error
	}
}

func newHealthyRunner(goroot string) *fakeRunner {
	gofmtPath := filepath.Join(goroot, "bin", "gofmt")
	return &fakeRunner{
		bins: map[string]string{
			"gofmt":         gofmtPath,
			"golangci-lint": "/usr/local/bin/golangci-lint",
			"git":           "/usr/bin/git",
		},
		outputs: map[string]struct {
			out, errOut []byte
			err         error
		}{
			"go env GOVERSION GOROOT":                {out: []byte("go1.26.1\n" + goroot + "\n")},
			"/usr/local/bin/golangci-lint --version": {out: []byte("golangci-lint has version 2.15.0")},
			"git config --get core.hooksPath":        {err: errors.New("exit status 1")},
			"git config --unset-all core.hooksPath":  {out: []byte("")},
			"git rev-parse --git-path hooks":         {out: []byte(".git/hooks\n")},
			"go mod tidy -diff":                      {out: []byte("")},
			"go vet ./...":                           {out: []byte("")},
			"/usr/local/bin/golangci-lint run --max-issues-per-linter=1 --max-same-issues=1 ./...": {out: []byte("")},
			"/usr/local/bin/golangci-lint run ./...":                                               {out: []byte("")},
			"go test -failfast ./cmd/... ./internal/...":                                           {out: []byte("ok\n")},
			"git diff --cached --name-only --diff-filter=ACM":                                      {out: []byte("pkg/a.go\n")},
		},
	}
}

func (f *fakeRunner) LookPath(file string) (string, error) {
	if p, ok := f.bins[file]; ok {
		return p, nil
	}
	return "", errors.New("not found: " + file)
}

func (f *fakeRunner) Run(ctx context.Context, _ string, name string, args ...string) ([]byte, []byte, error) {
	if d := time.Duration(f.delayNs.Load()); d > 0 {
		select {
		case <-time.After(d):
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		}
	}
	key := strings.TrimSpace(name + " " + strings.Join(args, " "))
	if res, ok := f.outputs[key]; ok {
		return res.out, res.errOut, res.err
	}
	if strings.HasPrefix(key, "go test") && strings.Contains(key, "-coverprofile=") {
		for _, a := range args {
			if p, ok := strings.CutPrefix(a, "-coverprofile="); ok {
				_ = os.WriteFile(p, []byte("mode: set\nexample.com/mod/pkg/a.go:1.1,5.2 4 1\nexample.com/mod/pkg/a.go:1.1,5.2 4 1\nexample.com/mod/pkg/b.go:1.1,5.2 6 1\n"), 0o600)
			}
		}
		return []byte("ok\n"), nil, nil
	}
	if strings.HasPrefix(key, "go tool cover -func=") {
		return []byte("example.com/mod/pkg/a.go:3:\tAdd\t100.0%\ntotal:\t(statements)\t90.0%\n"), nil, nil
	}
	if strings.HasPrefix(key, "go test -run=^$ -bench=.") {
		return []byte("BenchmarkDecode-8\t1000\t1250 ns/op\t64.50 MB/s\t256 B/op\t3 allocs/op\nBenchmarkEncode-8\t2000\t800 ns/op\t128 B/op\t1 allocs/op\n"), nil, nil
	}
	if strings.HasPrefix(key, "go test ") && strings.Contains(key, "-fuzz=") {
		return []byte("PASS\n"), nil, nil
	}
	return nil, nil, nil
}

func writeSampleRepo(t *testing.T) (dir, goroot string) {
	t.Helper()
	dir = t.TempDir()
	goroot = filepath.Join(dir, ".fake-goroot")
	_ = os.MkdirAll(filepath.Join(goroot, "bin"), 0o755)
	_ = os.WriteFile(filepath.Join(goroot, "bin", "gofmt"), []byte("#!/bin/sh\n"), 0o600)
	_ = os.MkdirAll(filepath.Join(dir, ".git", "hooks"), 0o750)
	_ = os.WriteFile(filepath.Join(dir, ".git", "hooks", "pre-commit"), []byte(managedPreCommitScript), 0o600)
	_ = os.Chmod(filepath.Join(dir, ".git", "hooks", "pre-commit"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/mod\n\ngo 1.26\n"), 0o600)
	_ = os.MkdirAll(filepath.Join(dir, "pkg"), 0o755)
	src := "package pkg\n\n// Add sums two ints.\n/*\nmulti-line block comment\n*/\nvar _ = 1 /* trailing */\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	_ = os.WriteFile(filepath.Join(dir, "pkg", "a.go"), []byte(src), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "pkg", "view.tmpl"), []byte("hello {{ .Name }}\n"), 0o600)
	fuzzSrc := "package pkg\n\nimport \"testing\"\n\nfunc FuzzAdd(f *testing.F) {\n\tf.Fuzz(func(t *testing.T, a int) { _ = Add(a, 1) })\n}\n"
	_ = os.WriteFile(filepath.Join(dir, "pkg", "a_test.go"), []byte(fuzzSrc), 0o600)
	return dir, goroot
}

func newTestEnv(dir, goroot string) (*env, *fakeRunner, *bytes.Buffer, *bytes.Buffer) {
	r := newHealthyRunner(goroot)
	var out, errOut bytes.Buffer
	return &env{
		dir:       dir,
		stdout:    &out,
		stderr:    &errOut,
		stdin:     strings.NewReader("BenchmarkPipe-8\t500\t900 ns/op\t64 B/op\t1 allocs/op\n"),
		runner:    r,
		goVersion: "go1.26.1",
		ttyErr:    true,
	}, r, &out, &errOut
}

func TestDoctorCheckHooksTimeoutAndFailfast(t *testing.T) {
	dir, goroot := writeSampleRepo(t)
	e, r, out, errBuf := newTestEnv(dir, goroot)

	if code := e.run([]string{"doctor", "-hooks=true", "-color=always", "-out=json"}); code != 0 || !strings.Contains(out.String(), "\033[") {
		t.Fatalf("colored doctor json failed: code=%d out=%q", code, out.String())
	}
	if code := e.run([]string{"doctor", "-color=never"}); code != 0 {
		t.Fatalf("doctor table failed: %d", code)
	}
	if code := e.run([]string{"hooks", "-install"}); code != 0 {
		t.Fatalf("hooks -install failed: %d", code)
	}
	if code := e.run([]string{"hooks", "-status"}); code != 0 {
		t.Fatalf("hooks -status failed: %d", code)
	}
	if code := e.run([]string{"check", "-all", "-test=true", "-tick=0"}); code != 0 {
		t.Fatalf("check -all failed: code=%d stderr=%s", code, errBuf.String())
	}
	if code := e.run([]string{"pre-commit", "-lint=never", "-tick=0"}); code != 0 {
		t.Fatalf("pre-commit staged failed: %d", code)
	}

	// Inline spinner tick + hard timeout auto-kill
	r.delayNs.Store(int64(35 * time.Millisecond))
	if code := e.run([]string{"check", "-all", "-tick=10ms", "-timeout=250ms"}); code != 0 {
		t.Fatalf("expected fast delayed command under timeout to pass: %d (%s)", code, errBuf.String())
	}
	r.delayNs.Store(int64(150 * time.Millisecond))
	if code := e.run([]string{"check", "-all", "-tick=10ms", "-timeout=25ms"}); code == 0 {
		t.Fatal("expected check to auto-kill and fail when command exceeds -timeout")
	}
	r.delayNs.Store(0)

	// Unformatted file + -fix + -failfast=false
	badGo := filepath.Join(dir, "pkg", "bad.go")
	_ = os.WriteFile(badGo, []byte("package pkg\nfunc  Bad( ) {}\n"), 0o600)
	if code := e.run([]string{"check", "-all", "-failfast=false", "-warn-loc=1", "-tick=0"}); code == 0 {
		t.Fatal("expected check to fail on unformatted + LOC")
	}
	if code := e.run([]string{"check", "-all", "-fix", "-tick=0"}); code == 0 {
		t.Fatal("expected check -fix to exit non-zero for re-staging")
	}
	if code := e.run([]string{"check", "-all", "-tick=0"}); code != 0 {
		t.Fatalf("expected check to pass after -fix: %s", errBuf.String())
	}

	// Direct dependency violation when -max-deps=0 vs -max-deps=2
	_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/mod\n\ngo 1.26\n\nrequire example.com/single v1.0.0\nrequire (\n\texample.com/dep v1.0.0 // comment\n\texample.com/ind v1.0.0 // indirect\n)\n"), 0o600)
	if code := e.run([]string{"check", "-all", "-tick=0"}); code == 0 {
		t.Fatal("expected zero-dep check to fail")
	}
	if code := e.run([]string{"check", "-all", "-max-deps=2", "-tick=0"}); code != 0 {
		t.Fatal("expected -max-deps=2 to pass")
	}

	// Newer Go toolchain satisfies minimum go.mod directive
	e.goVersion = "go1.27.5"
	if code := e.run([]string{"doctor"}); code != 0 {
		t.Fatalf("expected newer Go runtime to pass: %d", code)
	}
	if !versionAtLeast("1.27.5", "1.26") || versionAtLeast("1.25.4", "1.26") || versionAtLeast("devel", "1.26") || versionAtLeast("1.x", "1.26") {
		t.Fatal("unexpected versionAtLeast result")
	}

	// Toolchain failure branches
	e.goVersion = "go1.25.4"
	if code := e.run([]string{"doctor"}); code == 0 {
		t.Fatal("expected older Go version to fail")
	}
	e.goVersion = "go1.26.1"
	r.bins["gofmt"] = "/usr/bin/other-gofmt"
	if code := e.run([]string{"doctor"}); code == 0 {
		t.Fatal("expected mismatched gofmt path to fail")
	}
	delete(r.bins, "golangci-lint")
	if code := e.run([]string{"check", "-all"}); code == 0 {
		t.Fatal("expected missing golangci-lint to fail")
	}
}

func TestLOCCoverBenchFuzzLoggerAndCLI(t *testing.T) {
	dir, goroot := writeSampleRepo(t)
	e, r, out, _ := newTestEnv(dir, goroot)
	e.ttyErr = false

	for _, m := range []string{"table", "markdown", "log", "json"} {
		out.Reset()
		if code := e.run([]string{"loc", "-top=1", "-out=" + m, "-color=always"}); code != 0 {
			t.Fatalf("loc -out=%s failed: %d", m, code)
		}
	}
	if code := e.run([]string{"loc", "-out=bogus"}); code != 2 {
		t.Fatalf("expected exit 2 on invalid -out, got %d", code)
	}
	if code := e.run([]string{"loc", "-warn-loc=1", "-fail-on-warn"}); code == 0 {
		t.Fatal("expected loc -warn-loc=1 -fail-on-warn to fail")
	}

	// Non-TTY tick path + cover modes
	r.delayNs.Store(int64(25 * time.Millisecond))
	if code := e.run([]string{"cover", "-by=file", "-count=1", "-top=1", "-tick=10ms"}); code != 0 {
		t.Fatalf("cover with non-tty tick failed: %d", code)
	}
	r.delayNs.Store(0)

	for _, args := range [][]string{
		{"cover", "-by=pkg", "-out=md", "-tick=0"},
		{"cover", "-by=func", "-out=table", "-color=always", "-tick=0"},
		{"cover", "-by=func", "-out=md", "-tick=0"},
		{"cover", "-by=func", "-out=log", "-tick=0"},
		{"cover", "-by=file", "-out=json", "-color=never", "-tick=0"},
	} {
		if code := e.run(args); code != 0 {
			t.Fatalf("%v failed: %d", args, code)
		}
	}
	if code := e.run([]string{"cover", "-by=invalid"}); code != 2 {
		t.Fatalf("expected exit 2 on invalid -by, got %d", code)
	}
	lowProf := filepath.Join(dir, "low.out")
	_ = os.WriteFile(lowProf, []byte("mode: set\nexample.com/mod/pkg/a.go:1.1,5.2 10 0\n"), 0o600)
	if code := e.run([]string{"cover", "-profile=" + lowProf, "-min-total=50"}); code == 0 {
		t.Fatal("expected min-total breach to fail")
	}
	if code := e.run([]string{"cover", "-profile=" + lowProf, "-warn-cover=80", "-fail-on-warn"}); code == 0 {
		t.Fatal("expected low file cover to fail")
	}

	// Bench modes: runner, stdin ('-'), save, baseline regression, json/log
	baseFile := filepath.Join(dir, "base.bench")
	if code := e.run([]string{"bench", "-sort=bytes", "-top=1", "-save=" + baseFile, "-tick=0"}); code != 0 {
		t.Fatalf("bench -save failed: %d", code)
	}
	if code := e.run([]string{"bench", "-in=-", "-sort=ns"}); code != 0 {
		t.Fatalf("bench stdin failed: %d", code)
	}
	regressed := filepath.Join(dir, "new.bench")
	_ = os.WriteFile(regressed, []byte("BenchmarkDecode-8\t1000\t2000 ns/op\t256 B/op\t3 allocs/op\n"), 0o600)
	if code := e.run([]string{"bench", "-in=" + regressed, "-baseline=" + baseFile, "-max-regress=10"}); code == 0 {
		t.Fatal("expected benchmark regression >10% to fail")
	}
	if code := e.run([]string{"bench", "-in=" + regressed, "-sort=allocs", "-out=json", "-color=always"}); code != 0 {
		t.Fatalf("bench colored json failed: %d", code)
	}
	if code := e.run([]string{"bench", "-in=" + regressed, "-out=log"}); code != 0 {
		t.Fatalf("bench log failed: %d", code)
	}

	// Fuzz list & run + All + osRunner smoke
	if code := e.run([]string{"fuzz", "-list", "-out=json"}); code != 0 {
		t.Fatalf("fuzz -list json failed: %d", code)
	}
	if code := e.run([]string{"fuzz", "-list"}); code != 0 {
		t.Fatalf("fuzz -list text failed: %d", code)
	}
	if code := e.run([]string{"fuzz", "-time=1s", "-tick=0"}); code != 0 {
		t.Fatalf("fuzz run failed: %d", code)
	}
	if code := e.run([]string{"all", "-tick=0"}); code != 0 {
		t.Fatalf("all failed: %d", code)
	}
	if _, err := (osRunner{}).LookPath("go"); err == nil {
		_, _, _ = (osRunner{}).Run(context.Background(), ".", "go", "version")
	}

	// Exercise slog colorHandler + JSON logger
	var logBuf bytes.Buffer
	lg := newLogger("debug", "always", "table", &logBuf).With("k", "v with space").WithGroup("grp")
	lg.Debug("dbg", slog.Float64("f", 1.5))
	lg.Warn("wrn")
	lg.Error("err")
	newLogger("warn", "never", "json", &logBuf).Warn("j")

	_ = defaultEnv()
	if code := e.run([]string{"version"}); code != 0 {
		t.Fatalf("version failed: %d", code)
	}
	_ = formatVersion(&debug.BuildInfo{
		Main:      debug.Module{Version: "v0.5.0"},
		GoVersion: "go1.26.1",
		Settings:  []debug.BuildSetting{{Key: "vcs.revision", Value: "1234567890abcdef"}, {Key: "vcs.modified", Value: "true"}},
	}, true, "go1.26.1")
	if code := e.run([]string{"--help"}); code != 0 {
		t.Fatalf("help failed: %d", code)
	}
	if code := e.run(nil); code != 2 || e.run([]string{"bogus"}) != 2 {
		t.Fatal("expected exit 2 on invalid args")
	}
}

func TestFuzzAndBenchEdgeBranches(t *testing.T) {
	// 1. Empty repo with zero Fuzz* targets + non-fuzz funcs in _test.go
	emptyDir, goroot := writeSampleRepo(t)
	_ = os.Remove(filepath.Join(emptyDir, "pkg", "a_test.go"))
	nonFuzz := "package main\n\nimport \"testing\"\n\nfunc TestPlain(t *testing.T) {}\nfunc Fuzz(f *testing.F) {}\nfunc FuzzBadSig() {}\nfunc FuzzValSig(f testing.F) {}\n"
	_ = os.WriteFile(filepath.Join(emptyDir, "root_test.go"), []byte(nonFuzz), 0o600)

	eEmpty, _, _, _ := newTestEnv(emptyDir, goroot)
	if code := eEmpty.run([]string{"fuzz", "-tick=0"}); code != 0 {
		t.Fatalf("expected 0 when no Fuzz* targets exist, got %d", code)
	}
	if code := eEmpty.run([]string{"fuzz", "-out=bogus"}); code != 2 || eEmpty.run([]string{" fuzz", "-badflag"}) != 2 {
		t.Fatal("expected exit 2 on invalid fuzz flags")
	}

	// 2. Multi-target sorting + fuzz execution failure branch
	dir, goroot2 := writeSampleRepo(t)
	_ = os.MkdirAll(filepath.Join(dir, "zpkg"), 0o755)
	multiFuzz := "package zpkg\n\nimport \"testing\"\n\nfunc FuzzZeta(f *testing.F) {}\nfunc FuzzAlpha(f *testing.F) {}\n"
	_ = os.WriteFile(filepath.Join(dir, "zpkg", "z_test.go"), []byte(multiFuzz), 0o600)

	e, r, _, _ := newTestEnv(dir, goroot2)
	if code := e.run([]string{"fuzz", "-list"}); code != 0 {
		t.Fatalf("multi-target fuzz -list failed: %d", code)
	}
	r.outputs["go test -parallel=4 -run=^$ -failfast -fuzz=^FuzzAdd$ -fuzztime=1s ./pkg"] = struct {
		out, errOut []byte
		err         error
	}{out: []byte("FAIL fuzz\n"), err: errors.New("exit status 1")}
	if code := e.run([]string{"fuzz", "-time=1s", "-failfast=true", "-tick=0"}); code == 0 {
		t.Fatal("expected failing fuzz target to return exit 1")
	}

	// 3. Bench error & tie-breaker branches
	tieBench := filepath.Join(dir, "tie.bench")
	tieData := strings.Join([]string{
		"PASS",
		"BenchmarkNotInt abc 100 ns/op",
		"BenchmarkTieB-8\t100\t500 ns/op\t64 B/op\t2 allocs/op",
		"BenchmarkTieA-8\t100\t500 ns/op\t64 B/op\t2 allocs/op",
	}, "\n") + "\n"
	_ = os.WriteFile(tieBench, []byte(tieData), 0o600)
	for _, s := range []string{"ns", "bytes", "allocs"} {
		if code := e.run([]string{"bench", "-in=" + tieBench, "-sort=" + s}); code != 0 {
			t.Fatalf("bench tie-break sort=%s failed: %d", s, code)
		}
	}
	if code := e.run([]string{"bench", "-in=/nonexistent/bench.out"}); code == 0 {
		t.Fatal("expected missing -in file to fail")
	}
	if code := e.run([]string{"bench", "-in=" + tieBench, "-baseline=/nonexistent/base.out"}); code == 0 {
		t.Fatal("expected missing -baseline file to fail")
	}
	if code := e.run([]string{"bench", "-out=bogus"}); code != 2 || e.run([]string{"bench", "-badflag"}) != 2 {
		t.Fatal("expected exit 2 on invalid bench flags")
	}
}
