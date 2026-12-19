package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"go/format"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	managedHookMarker      = "managed-by: apic-internal-exert"
	managedPreCommitScript = "#!/bin/sh\n# managed-by: apic-internal-exert\nset -eu\nexec make pre-commit\n"
)

func (e *env) resolveGitHooksDir(ctx context.Context, dir string) (string, error) {
	out, errOut, err := e.runner.Run(ctx, dir, "git", "rev-parse", "--git-path", "hooks")
	if err != nil {
		return "", fmt.Errorf("git rev-parse --git-path hooks: %w (%s)", err, strings.TrimSpace(string(errOut)))
	}
	hooksDir := strings.TrimSpace(string(out))
	if hooksDir == "" {
		return "", fmt.Errorf("empty git hooks path")
	}
	if !filepath.IsAbs(hooksDir) {
		hooksDir = filepath.Join(dir, hooksDir)
	}
	return hooksDir, nil
}

func (e *env) gitHookStatus(ctx context.Context, dir string) (string, bool) {
	if out, _, err := e.runner.Run(ctx, dir, "git", "config", "--get", "core.hooksPath"); err == nil && strings.TrimSpace(string(out)) != "" {
		return strings.TrimSpace(string(out)), false
	}
	hooksDir, err := e.resolveGitHooksDir(ctx, dir)
	if err != nil {
		return "", false
	}
	hookPath := filepath.Join(hooksDir, "pre-commit")
	info, err := os.Stat(hookPath)
	if err != nil || info.Mode()&0o111 == 0 {
		return hookPath, false
	}
	raw, err := os.ReadFile(hookPath)
	if err != nil || !strings.Contains(string(raw), managedHookMarker) {
		return hookPath, false
	}
	return hookPath, true
}

func (e *env) runHooks(args []string) int {
	fsFlag := flag.NewFlagSet("hooks", flag.ContinueOnError)
	fsFlag.SetOutput(io.Discard)
	opts := bindOutputFlags(fsFlag, e.dir)
	install := fsFlag.Bool("install", false, "Install managed pre-commit hook into git hooks dir")
	status := fsFlag.Bool("status", false, "Check whether managed git pre-commit hook is installed")
	if err := fsFlag.Parse(args); err != nil {
		return 2
	}
	log := newLogger(opts.level, opts.color, opts.out, e.stderr)
	if *install || !*status {
		return e.installGitHooks(log, opts.dir)
	}
	hookPath, ok := e.gitHookStatus(context.Background(), opts.dir)
	if !ok {
		log.Error("git hooks not active", slog.String("hook", hookPath))
		return 1
	}
	log.Info("git hooks active", slog.String("hook", hookPath))
	return 0
}

func (e *env) runCheck(args []string) int {
	fsFlag := flag.NewFlagSet("check", flag.ContinueOnError)
	fsFlag.SetOutput(io.Discard)
	opts := bindOutputFlags(fsFlag, e.dir)
	install := fsFlag.Bool("install", false, "Install managed pre-commit hook into git hooks dir")
	allFiles := fsFlag.Bool("all", false, "Check all repo .go files instead of only git-staged files")
	fix := fsFlag.Bool("fix", false, "Auto-format unformatted .go files with gofmt")
	failFast := fsFlag.Bool("failfast", true, "Abort immediately on the first failing gate")
	timeout := fsFlag.Duration("timeout", 20*time.Second, "Per-step execution timeout (0 = unlimited)")
	maxDeps := fsFlag.Int("max-deps", 0, "Maximum allowed direct dependencies in go.mod (-1 = unlimited)")
	tidy := fsFlag.Bool("tidy", true, "Verify go.mod/go.sum cleanliness via go mod tidy -diff")
	strictGo := fsFlag.Bool("strict-go", true, "Require Go toolchain to satisfy go.mod minimum")
	warnLOC := fsFlag.Int("warn-loc", 450, "Fail if any source/template file exceeds this LOC")
	runVet := fsFlag.Bool("vet", true, "Run go vet ./...")
	lintMode := fsFlag.String("lint", "always", "Run golangci-lint: always/true (default) or never/false")
	lintMajor := fsFlag.Int("lint-major", 2, "Required golangci-lint major version when lint is enabled")
	runTests := fsFlag.Bool("test", false, "Also run go test ./cmd/... ./internal/...")
	tick := fsFlag.Duration("tick", 500*time.Millisecond, "Heartbeat interval for long commands (0 to disable)")
	if err := fsFlag.Parse(args); err != nil {
		return 2
	}

	log := newLogger(opts.level, opts.color, opts.out, e.stderr)
	if *install {
		return e.installGitHooks(log, opts.dir)
	}

	start := time.Now()
	failed := false
	abort := func() int {
		elapsed := time.Since(start).Round(10 * time.Millisecond)
		log.Error("pre-commit failed", slog.String("elapsed", elapsed.String()))
		return 1
	}

	wantLint := !isDisabled(*lintMode)
	reqLintMajor := 0
	if wantLint {
		reqLintMajor = *lintMajor
	}

	// 0. Toolchain readiness gate
	doc := e.evaluateDoctor(opts.dir, *strictGo, reqLintMajor, false)
	if !doc.OK {
		for _, c := range doc.Checks {
			if !c.OK {
				log.Error("toolchain check failed", slog.String("check", c.Name), slog.String("detail", c.Detail))
			}
		}
		return abort()
	}

	// 1. gofmt check
	if err := e.checkGoFmt(log, opts.dir, *allFiles, *fix); err != nil {
		log.Error("gofmt check failed", slog.Any("err", err))
		failed = true
		if *failFast {
			return abort()
		}
	}

	// 2. Direct dependency ceiling on go.mod
	if *maxDeps >= 0 {
		if err := checkDepsLimit(log, opts.dir, *maxDeps); err != nil {
			log.Error("dependency check failed", slog.Any("err", err))
			failed = true
			if *failFast {
				return abort()
			}
		}
	}

	// 3. go mod tidy -diff check
	if *tidy {
		out, errOut, err := e.execTask(log, opts.dir, "go mod tidy -diff", 0, *timeout, "go", "mod", "tidy", "-diff")
		if err != nil {
			fmt.Fprint(e.stderr, string(out))
			fmt.Fprint(e.stderr, string(errOut))
			failed = true
			if *failFast {
				return abort()
			}
		}
	}

	// 4. LOC ceiling
	if *warnLOC > 0 {
		if err := checkLOCCap(log, opts.dir, *warnLOC); err != nil {
			log.Error("loc check failed", slog.Any("err", err))
			failed = true
			if *failFast {
				return abort()
			}
		}
	}

	// 5. go vet ./...
	if *runVet {
		stdout, stderr, err := e.execTask(log, opts.dir, "go vet", *tick, *timeout, "go", "vet", "./...")
		if err != nil {
			fmt.Fprint(e.stderr, string(stdout))
			fmt.Fprint(e.stderr, string(stderr))
			failed = true
			if *failFast {
				return abort()
			}
		}
	}

	// 6. Mandatory golangci-lint
	if wantLint {
		if err := e.runGolangciLint(log, opts.dir, *tick, *timeout, *failFast); err != nil {
			failed = true
			if *failFast {
				return abort()
			}
		}
	}

	// 7. Optional go test
	if *runTests {
		testArgs := []string{"test"}
		if *failFast {
			testArgs = append(testArgs, "-failfast")
		}
		testArgs = append(testArgs, "./cmd/...", "./internal/...")
		stdout, stderr, err := e.execTask(log, opts.dir, "go test", *tick, *timeout, "go", testArgs...)
		if err != nil {
			fmt.Fprint(e.stderr, string(stdout))
			fmt.Fprint(e.stderr, string(stderr))
			failed = true
		}
	}

	if failed {
		return abort()
	}
	elapsed := time.Since(start).Round(10 * time.Millisecond)
	log.Info("pre-commit passed", slog.String("elapsed", elapsed.String()))
	return 0
}

func isDisabled(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "never", "off", "false", "0":
		return true
	default:
		return false
	}
}

func (e *env) installGitHooks(log *slog.Logger, dir string) int {
	ctx := context.Background()
	_, _, _ = e.runner.Run(ctx, dir, "git", "config", "--unset-all", "core.hooksPath")
	hooksDir, err := e.resolveGitHooksDir(ctx, dir)
	if err != nil {
		log.Error("resolve git hooks dir failed", slog.Any("err", err))
		return 1
	}
	if err := os.MkdirAll(hooksDir, 0o750); err != nil {
		log.Error("mkdir git hooks dir failed", slog.String("dir", hooksDir), slog.Any("err", err))
		return 1
	}
	hookPath := filepath.Join(hooksDir, "pre-commit")
	if err := os.WriteFile(hookPath, []byte(managedPreCommitScript), 0o600); err != nil {
		log.Error("write pre-commit hook failed", slog.String("path", hookPath), slog.Any("err", err))
		return 1
	}
	//nolint:gosec // G302: git hook scripts must have the executable bit set
	if err := os.Chmod(hookPath, 0o755); err != nil {
		log.Error("chmod hook failed", slog.String("path", hookPath), slog.Any("err", err))
		return 1
	}
	log.Info("installed git hooks", slog.String("hook", hookPath))
	return 0
}

func (e *env) checkGoFmt(log *slog.Logger, dir string, allFiles, fix bool) error {
	var files []string
	var err error
	if allFiles {
		files, err = collectAllGoFiles(dir)
	} else {
		files, err = e.collectStagedGoFiles(dir)
	}
	if err != nil {
		return err
	}
	if len(files) == 0 {
		log.Info("gofmt ok", slog.Int("files", 0))
		return nil
	}

	var bad []string
	for _, rel := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		raw, err := os.ReadFile(full)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		formatted, err := format.Source(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		if !bytes.Equal(raw, formatted) {
			bad = append(bad, rel)
			if fix {
				if err := os.WriteFile(full, formatted, 0o600); err != nil {
					return err
				}
				log.Warn("formatted file (re-stage with git add)", slog.String("file", rel))
			} else {
				log.Warn("unformatted file", slog.String("file", rel))
			}
		}
	}
	if len(bad) > 0 {
		if fix {
			return fmt.Errorf("formatted %d file(s); review and re-stage before committing", len(bad))
		}
		return fmt.Errorf("%d unformatted file(s); run: gofmt -w %s", len(bad), strings.Join(bad, " "))
	}
	log.Info("gofmt ok", slog.Int("files", len(files)))
	return nil
}

func (e *env) collectStagedGoFiles(dir string) ([]string, error) {
	out, _, err := e.runner.Run(context.Background(), dir, "git", "diff", "--cached", "--name-only", "--diff-filter=ACM")
	if err != nil {
		return nil, fmt.Errorf("git diff --cached: %w", err)
	}
	var files []string
	for line := range strings.SplitSeq(string(out), "\n") {
		p := strings.TrimSpace(line)
		if p != "" && strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_gen.go") && !strings.HasSuffix(p, "_gen_test.go") {
			files = append(files, p)
		}
	}
	sort.Strings(files)
	return files, nil
}

func collectAllGoFiles(root string) ([]string, error) {
	skip := map[string]bool{
		".git": true, ".cache": true, "vendor": true,
		"testdata": true, "node_modules": true,
	}
	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		name := d.Name()
		if d.IsDir() {
			if p != root && (skip[name] || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_gen.go") || strings.HasSuffix(name, "_gen_test.go") {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			rel = p
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(files)
	return files, err
}

func checkDepsLimit(log *slog.Logger, dir string, maxDeps int) error {
	_, _, directDeps, err := readGoModInfo(dir)
	if err != nil {
		return err
	}
	if directDeps > maxDeps {
		if maxDeps == 0 {
			return fmt.Errorf("go.mod must remain zero-dependency; found %d direct dependency requirement(s)", directDeps)
		}
		return fmt.Errorf("go.mod has %d direct dependencies (max allowed: %d)", directDeps, maxDeps)
	}
	if maxDeps == 0 {
		log.Info("zero-dep go.mod ok")
	} else {
		log.Info("go.mod dependency ceiling ok", slog.Int("deps", directDeps), slog.Int("max_deps", maxDeps))
	}
	return nil
}

func checkLOCCap(log *slog.Logger, dir string, limit int) error {
	rows, err := collectLOC(dir, false)
	if err != nil {
		return err
	}
	var exceeded []string
	for _, r := range rows {
		if r.LOC > limit {
			exceeded = append(exceeded, fmt.Sprintf("%s (%d)", r.Path, r.LOC))
			log.Warn("file exceeds LOC threshold",
				slog.String("file", r.Path),
				slog.Int("loc", r.LOC),
				slog.Int("limit", limit),
			)
		}
	}
	if len(exceeded) > 0 {
		return fmt.Errorf("%d file(s) exceed %d LOC: %s", len(exceeded), limit, strings.Join(exceeded, ", "))
	}
	log.Info("loc ceiling ok", slog.Int("files", len(rows)), slog.Int("limit", limit))
	return nil
}

func (e *env) runGolangciLint(log *slog.Logger, dir string, tick, timeout time.Duration, failFast bool) error {
	bin, err := e.runner.LookPath("golangci-lint")
	if err != nil {
		log.Error("golangci-lint not found in PATH")
		return err
	}
	args := []string{"run"}
	if failFast {
		args = append(args, "--max-issues-per-linter=1", "--max-same-issues=1")
	}
	args = append(args, "./...")
	stdout, stderr, err := e.execTask(log, dir, "golangci-lint", tick, timeout, bin, args...)
	if err != nil {
		fmt.Fprint(e.stderr, string(stdout))
		fmt.Fprint(e.stderr, string(stderr))
		return err
	}
	return nil
}
