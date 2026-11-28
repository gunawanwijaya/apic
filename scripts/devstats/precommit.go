package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func runPreCommit(args []string) int {
	fsFlag := flag.NewFlagSet("pre-commit", flag.ContinueOnError)
	opts := bindOutputFlags(fsFlag)
	install := fsFlag.Bool("install", false, "Configure git core.hooksPath to .githooks and chmod hook")
	allFiles := fsFlag.Bool("all", false, "Check all repo .go files instead of only git-staged files")
	fix := fsFlag.Bool("fix", false, "Auto-format unformatted .go files with gofmt")
	warnLOC := fsFlag.Int("warn-loc", 450, "Fail if any compiler/template file exceeds this LOC")
	runVet := fsFlag.Bool("vet", true, "Run go vet ./...")
	lintMode := fsFlag.String("lint", "auto", "Run golangci-lint if available: auto, always, or never")
	runTests := fsFlag.Bool("test", false, "Also run go test ./...")
	tick := fsFlag.Duration("tick", 2*time.Second, "Heartbeat interval for long commands (0 to disable)")
	if err := fsFlag.Parse(args); err != nil {
		return 2
	}

	log := newLogger(opts.level, opts.color, os.Stderr)
	if *install {
		return installGitHooks(log)
	}

	start := time.Now()
	failed := false

	// 1. gofmt check (in-process go/format, zero subprocess overhead)
	if err := checkGoFmt(log, *allFiles, *fix); err != nil {
		log.Error("gofmt check failed", slog.Any("err", err))
		failed = true
	}

	// 2. Zero third-party dependency guard on go.mod
	if err := checkZeroDeps(log); err != nil {
		log.Error("dependency check failed", slog.Any("err", err))
		failed = true
	}

	// 3. 450 LOC ceiling (reuses collectLOC in-process)
	if *warnLOC > 0 {
		if err := checkLOCCap(log, *warnLOC); err != nil {
			log.Error("loc check failed", slog.Any("err", err))
			failed = true
		}
	}

	// 4. go vet ./...
	if *runVet {
		cmd := exec.Command("go", "vet", "./...")
		stdout, stderr, err := runCmdWithTicker(log, "go vet", *tick, cmd)
		if err != nil {
			fmt.Fprint(os.Stderr, string(stdout))
			fmt.Fprint(os.Stderr, string(stderr))
			failed = true
		}
	}

	// 5. Optional golangci-lint
	if err := maybeRunGolangciLint(log, *lintMode, *tick); err != nil {
		failed = true
	}

	// 6. Optional go test ./...
	if *runTests {
		cmd := exec.Command("go", "test", "./cmd/...", "./internal/...")
		stdout, stderr, err := runCmdWithTicker(log, "go test", *tick, cmd)
		if err != nil {
			fmt.Fprint(os.Stderr, string(stdout))
			fmt.Fprint(os.Stderr, string(stderr))
			failed = true
		}
	}

	elapsed := time.Since(start).Round(10 * time.Millisecond)
	if failed {
		log.Error("pre-commit failed", slog.String("elapsed", elapsed.String()))
		return 1
	}
	log.Info("pre-commit passed", slog.String("elapsed", elapsed.String()))
	return 0
}

func installGitHooks(log *slog.Logger) int {
	hookPath := filepath.Join(".githooks", "pre-commit")
	if _, err := os.Stat(hookPath); err != nil {
		log.Error("hook file missing", slog.String("path", hookPath), slog.Any("err", err))
		return 1
	}
	if err := os.Chmod(hookPath, 0o755); err != nil {
		log.Error("chmod hook failed", slog.String("path", hookPath), slog.Any("err", err))
		return 1
	}
	cmd := exec.Command("git", "config", "core.hooksPath", ".githooks")
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Error("git config core.hooksPath failed", slog.Any("err", err), slog.String("out", strings.TrimSpace(string(out))))
		return 1
	}
	log.Info("installed git hooks", slog.String("hooksPath", ".githooks"), slog.String("hook", hookPath))
	return 0
}

func checkGoFmt(log *slog.Logger, allFiles, fix bool) error {
	var files []string
	var err error
	if allFiles {
		files, err = collectAllGoFiles(".")
	} else {
		files, err = collectStagedGoFiles()
	}
	if err != nil {
		return err
	}
	if len(files) == 0 {
		log.Info("gofmt ok", slog.Int("files", 0))
		return nil
	}

	var bad []string
	for _, p := range files {
		raw, err := os.ReadFile(p)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		formatted, err := format.Source(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		if !bytes.Equal(raw, formatted) {
			bad = append(bad, p)
			if fix {
				if err := os.WriteFile(p, formatted, 0o644); err != nil {
					return err
				}
				log.Warn("formatted file (re-stage with git add)", slog.String("file", p))
			} else {
				log.Warn("unformatted file", slog.String("file", p))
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

func collectStagedGoFiles() ([]string, error) {
	cmd := exec.Command("git", "diff", "--cached", "--name-only", "--diff-filter=ACM")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git diff --cached: %w", err)
	}
	var files []string
	for line := range strings.SplitSeq(string(out), "\n") {
		p := strings.TrimSpace(line)
		if p != "" && strings.HasSuffix(p, ".go") {
			files = append(files, p)
		}
	}
	sort.Strings(files)
	return files, nil
}

func collectAllGoFiles(root string) ([]string, error) {
	skip := map[string]bool{
		".git": true, "bin": true, "tmp": true, "vendor": true,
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
		files = append(files, filepath.ToSlash(p))
		return nil
	})
	sort.Strings(files)
	return files, err
}

func checkZeroDeps(log *slog.Logger) error {
	raw, err := os.ReadFile("go.mod")
	if err != nil {
		return err
	}
	for line := range strings.SplitSeq(string(raw), "\n") {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "require ") || strings.HasPrefix(s, "require(") {
			return fmt.Errorf("go.mod must remain zero-dependency; found %q", s)
		}
	}
	log.Info("zero-dep go.mod ok")
	return nil
}

func checkLOCCap(log *slog.Logger, limit int) error {
	rows, err := collectLOC(".", false)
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

func maybeRunGolangciLint(log *slog.Logger, mode string, tick time.Duration) error {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "never" || mode == "off" || mode == "false" {
		return nil
	}
	bin, err := exec.LookPath("golangci-lint")
	if err != nil {
		if mode == "always" || mode == "on" || mode == "true" {
			log.Error("golangci-lint not found in PATH")
			return err
		}
		log.Debug("golangci-lint not in PATH; skipping local lint")
		return nil
	}
	cmd := exec.Command(bin, "run", "./...")
	stdout, stderr, err := runCmdWithTicker(log, "golangci-lint", tick, cmd)
	if err != nil {
		fmt.Fprint(os.Stderr, string(stdout))
		fmt.Fprint(os.Stderr, string(stderr))
		return err
	}
	return nil
}
