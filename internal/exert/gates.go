package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	actionUsesRe = regexp.MustCompile(`^\s*(?:-\s+)?uses:\s*([^\s#]+)`)
	shaPinRe     = regexp.MustCompile(`@[0-9a-f]{40}$`)
)

var allowedRootEntries = map[string]bool{
	".cache":        true,
	".exert.jsonl":  true,
	".git":          true,
	".github":       true,
	".gitignore":    true,
	".golangci.yml": true,
	"LICENSE":       true,
	"Makefile":      true,
	"QUALITY.md":    true,
	"README.md":     true,
	"assets":        true,
	"cmd":           true,
	"doc.go":        true,
	"docs":          true,
	"examples":      true,
	"go.mod":        true,
	"go.sum":        true,
	"internal":      true,
	"web":           true,
}

func (e *env) runX06(args []string) int {
	fs := flag.NewFlagSet("x06", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opts := bindOutputFlags(fs, e.dir)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	wfDir := filepath.Join(opts.dir, ".github", "workflows")
	entries, err := os.ReadDir(wfDir)
	if err != nil {
		fmt.Fprintf(e.stderr, "x06: read workflows: %v\n", err)
		return 1
	}
	var bad []string
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		name := ent.Name()
		if !strings.HasSuffix(name, ".yml") && !strings.HasSuffix(name, ".yaml") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(wfDir, name))
		if err != nil {
			fmt.Fprintf(e.stderr, "x06: read %s: %v\n", name, err)
			return 1
		}
		for i, line := range strings.Split(string(raw), "\n") {
			m := actionUsesRe.FindStringSubmatch(line)
			if len(m) < 2 {
				continue
			}
			ref := strings.Trim(m[1], `"'`)
			if strings.HasPrefix(ref, "./") || strings.HasPrefix(ref, "docker://") {
				continue
			}
			if !shaPinRe.MatchString(ref) {
				bad = append(bad, fmt.Sprintf("%s:%d unpinned action %s", name, i+1, ref))
			}
		}
	}
	if len(bad) > 0 {
		sort.Strings(bad)
		for _, msg := range bad {
			fmt.Fprintln(e.stderr, "x06:", msg)
		}
		return 1
	}
	fmt.Fprintln(e.stdout, "x06: all GitHub Actions pinned by 40-char SHA")
	return 0
}

func (e *env) runX07(args []string) int {
	fs := flag.NewFlagSet("x07", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opts := bindOutputFlags(fs, e.dir)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	entries, err := os.ReadDir(opts.dir)
	if err != nil {
		fmt.Fprintf(e.stderr, "x07: read root: %v\n", err)
		return 1
	}
	var bad []string
	for _, ent := range entries {
		if !allowedRootEntries[ent.Name()] {
			bad = append(bad, fmt.Sprintf("disallowed root entry: %s", ent.Name()))
		}
	}
	canonPath := filepath.Join(opts.dir, ".exert.jsonl")
	raw, err := os.ReadFile(canonPath)
	if err != nil {
		bad = append(bad, fmt.Sprintf("missing .exert.jsonl: %v", err))
	} else {
		lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
		for i, line := range lines {
			if strings.TrimSpace(line) == "" {
				bad = append(bad, fmt.Sprintf(".exert.jsonl:%d blank line", i+1))
				continue
			}
			if !json.Valid([]byte(line)) {
				bad = append(bad, fmt.Sprintf(".exert.jsonl:%d invalid JSON", i+1))
			}
		}
	}
	if len(bad) > 0 {
		sort.Strings(bad)
		for _, msg := range bad {
			fmt.Fprintln(e.stderr, "x07:", msg)
		}
		return 1
	}
	fmt.Fprintln(e.stdout, "x07: clean root and valid .exert.jsonl")
	return 0
}

func (e *env) runExamples(args []string) int {
	fs := flag.NewFlagSet("examples", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opts := bindOutputFlags(fs, e.dir)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	ctx := context.Background()
	exDir := filepath.Join(opts.dir, "examples", "rest-openapi")
	steps := [][]string{
		{"go", "generate", "."},
		{"go", "vet", "./..."},
		{"go", "test", "-race", "-count=1", "./..."},
	}
	for _, step := range steps {
		out, errOut, err := e.runner.Run(ctx, exDir, step[0], step[1:]...)
		if err != nil {
			fmt.Fprintf(e.stderr, "examples (%s): %v\n%s%s\n", strings.Join(step, " "), err, string(out), string(errOut))
			return 1
		}
	}
	fmt.Fprintln(e.stdout, "examples: rest-openapi generate, vet, and race tests passed")
	return 0
}

type corpusSpec struct {
	pkg string
	url string
	ext string
}

var defaultCorpora = []corpusSpec{
	{pkg: "petstore", url: "https://petstore.swagger.io/v2/swagger.yaml", ext: "yaml"},
	{pkg: "stripe", url: "https://raw.githubusercontent.com/stripe/openapi/master/openapi/spec3.yaml", ext: "yaml"},
	{pkg: "github", url: "https://raw.githubusercontent.com/github/rest-api-description/main/descriptions/api.github.com/api.github.com.yaml", ext: "yaml"},
	{pkg: "openai", url: "https://raw.githubusercontent.com/openai/openai-openapi/manual_spec/openapi.yaml", ext: "yaml"},
}

func (e *env) runCorpus(args []string) int {
	fs := flag.NewFlagSet("corpus", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opts := bindOutputFlags(fs, e.dir)
	cacheDir := fs.String("cache", filepath.Join(".cache", "corpus"), "Persistent corpus cache directory")
	workDir := fs.String("work", filepath.Join(".cache", "exert", "tmp", "corpus"), "Temporary corpus build directory")
	refresh := fs.Bool("refresh", false, "Re-fetch cached upstream specs")
	keep := fs.Bool("keep", false, "Keep generated corpus modules under -work")
	fetchOnly := fs.Bool("fetch-only", false, "Only download and extract corpus archives into -cache")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	target := "all"
	if fs.NArg() > 0 {
		target = fs.Arg(0)
	}
	cacheAbs := *cacheDir
	if !filepath.IsAbs(cacheAbs) {
		cacheAbs = filepath.Join(opts.dir, cacheAbs)
	}
	workAbs := *workDir
	if !filepath.IsAbs(workAbs) {
		workAbs = filepath.Join(opts.dir, workAbs)
	}
	if err := os.RemoveAll(workAbs); err != nil {
		fmt.Fprintf(e.stderr, "corpus: clean work dir: %v\n", err)
		return 1
	}
	if err := os.MkdirAll(cacheAbs, 0o750); err != nil {
		fmt.Fprintf(e.stderr, "corpus: mkdir cache: %v\n", err)
		return 1
	}
	if err := os.MkdirAll(workAbs, 0o750); err != nil {
		fmt.Fprintf(e.stderr, "corpus: mkdir work: %v\n", err)
		return 1
	}
	if !*keep {
		defer func() { _ = os.RemoveAll(workAbs) }()
	}

	var specs []corpusSpec
	runTelegram := false
	runICCP := false
	switch target {
	case "all":
		specs = defaultCorpora
		runTelegram = true
		runICCP = true
	case "telegram":
		runTelegram = true
	case "iccp":
		runICCP = true
	default:
		for _, c := range defaultCorpora {
			if c.pkg == target {
				specs = append(specs, c)
			}
		}
		if len(specs) == 0 {
			fmt.Fprintf(e.stderr, "corpus: unknown target %q (valid: all|petstore|stripe|github|openai|telegram|iccp)\n", target)
			return 2
		}
	}

	ctx := context.Background()
	apicBin := filepath.Join(workAbs, "apic")
	hewBin := filepath.Join(workAbs, "hew")
	resolverBin := filepath.Join(workAbs, "resolver")
	if !*fetchOnly {
		if _, errOut, err := e.runner.Run(ctx, opts.dir, "go", "build", "-o", apicBin, "./cmd/apic"); err != nil {
			fmt.Fprintf(e.stderr, "corpus: build apic: %v\n%s\n", err, string(errOut))
			return 1
		}
		if runTelegram {
			if _, errOut, err := e.runner.Run(ctx, opts.dir, "go", "build", "-o", hewBin, "./examples/hew"); err != nil {
				fmt.Fprintf(e.stderr, "corpus: build hew: %v\n%s\n", err, string(errOut))
				return 1
			}
		}
		if runICCP {
			if _, errOut, err := e.runner.Run(ctx, opts.dir, "go", "build", "-o", resolverBin, "./examples/resolver/go"); err != nil {
				fmt.Fprintf(e.stderr, "corpus: build resolver: %v\n%s\n", err, string(errOut))
				return 1
			}
		}
	}

	for _, c := range specs {
		if err := e.execOpenAPICorpus(ctx, opts.dir, apicBin, cacheAbs, workAbs, c, *refresh, *fetchOnly); err != nil {
			fmt.Fprintf(e.stderr, "corpus (%s): %v\n", c.pkg, err)
			return 1
		}
	}
	if runTelegram && !*fetchOnly {
		if err := e.execTelegramCorpus(ctx, opts.dir, apicBin, hewBin, workAbs); err != nil {
			fmt.Fprintf(e.stderr, "corpus (telegram): %v\n", err)
			return 1
		}
	}
	if runICCP {
		if err := e.execICCPCorpus(ctx, opts.dir, apicBin, resolverBin, cacheAbs, workAbs, *refresh, *fetchOnly); err != nil {
			fmt.Fprintf(e.stderr, "corpus (iccp): %v\n", err)
			return 1
		}
	}
	fmt.Fprintf(e.stdout, "corpus: target %s passed\n", target)
	return 0
}

func (e *env) execOpenAPICorpus(ctx context.Context, root, apicBin, cacheDir, workDir string, c corpusSpec, refresh, fetchOnly bool) error {
	specPath := filepath.Join(cacheDir, c.pkg+"."+c.ext)
	info, err := os.Stat(specPath)
	if refresh || err != nil || info.Size() == 0 {
		if _, errOut, err := e.runner.Run(ctx, root, "curl", "-fsSL", c.url, "-o", specPath); err != nil {
			return fmt.Errorf("fetch %s: %w (%s)", c.url, err, strings.TrimSpace(string(errOut)))
		}
	}
	if fetchOnly {
		return nil
	}
	pkgDir := filepath.Join(workDir, c.pkg)
	if err := os.MkdirAll(pkgDir, 0o750); err != nil {
		return err
	}
	normPath := filepath.Join(pkgDir, c.pkg+".json")
	genPath := filepath.Join(pkgDir, c.pkg+"_gen.go")
	if _, errOut, err := e.runner.Run(ctx, root, apicBin, "convert", "-to", "openapi@3.2", "-in", specPath, "-out", normPath); err != nil {
		return fmt.Errorf("convert: %w (%s)", err, strings.TrimSpace(string(errOut)))
	}
	if _, errOut, err := e.runner.Run(ctx, root, apicBin, "generate", "-in", normPath, "-out", genPath, "-pkg", c.pkg); err != nil {
		return fmt.Errorf("generate: %w (%s)", err, strings.TrimSpace(string(errOut)))
	}
	return e.verifyCorpusGoMod(ctx, pkgDir, c.pkg)
}

func (e *env) execTelegramCorpus(ctx context.Context, root, apicBin, hewBin, workDir string) error {
	pkgDir := filepath.Join(workDir, "telegram")
	contractDir := filepath.Join(pkgDir, "contract")
	if err := os.MkdirAll(contractDir, 0o750); err != nil {
		return err
	}
	specPath := filepath.Join(pkgDir, "telegram.json")
	if _, errOut, err := e.runner.Run(ctx, root, hewBin, "pull", "telegram/bot", "-offline", "-out", specPath); err != nil {
		return fmt.Errorf("hew pull: %w (%s)", err, strings.TrimSpace(string(errOut)))
	}
	if _, errOut, err := e.runner.Run(ctx, root, apicBin, "generate", "-in", specPath, "-out", filepath.Join(pkgDir, "tgbot_gen.go"), "-pkg", "telegram"); err != nil {
		return fmt.Errorf("generate full: %w (%s)", err, strings.TrimSpace(string(errOut)))
	}
	if _, errOut, err := e.runner.Run(ctx, root, apicBin, "generate", "-in", specPath, "-out", filepath.Join(contractDir, "contract_gen.go"), "-pkg", "contract", "-components", "none"); err != nil {
		return fmt.Errorf("generate contract: %w (%s)", err, strings.TrimSpace(string(errOut)))
	}
	return e.verifyCorpusGoMod(ctx, pkgDir, "telegram")
}

func (e *env) verifyCorpusGoMod(ctx context.Context, pkgDir, pkg string) error {
	for _, step := range [][]string{
		{"go", "mod", "init", "example.com/corpus/" + pkg},
		{"go", "vet", "./..."},
		{"go", "build", "./..."},
	} {
		if _, errOut, err := e.runner.Run(ctx, pkgDir, step[0], step[1:]...); err != nil {
			return fmt.Errorf("%s: %w (%s)", strings.Join(step, " "), err, strings.TrimSpace(string(errOut)))
		}
	}
	return nil
}

func (e *env) runX02(args []string) int {
	fs := flag.NewFlagSet("x02", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opts := bindOutputFlags(fs, e.dir)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	ctx := context.Background()
	out, errOut, err := e.runner.Run(ctx, opts.dir, "env", "GOOS=wasip1", "GOARCH=wasm", "go", "list", "-f", "{{range .Deps}}{{.}}\n{{end}}", "./cmd/apic")
	if err != nil {
		fmt.Fprintf(e.stderr, "x02: go list wasm deps failed: %v\n%s\n", err, string(errOut))
		return 1
	}
	forbidden := []string{
		"flag",
		"go",
		"html/template",
		"log/slog",
		"net/http",
		"os/exec",
		"os/signal",
		"testing",
		"text/template",
		"github.com/gunawanwijaya/apic/internal/backend",
		"github.com/gunawanwijaya/apic/internal/exert",
		"github.com/gunawanwijaya/apic/internal/termui",
	}
	var bad []string
	for line := range strings.SplitSeq(string(out), "\n") {
		dep := strings.TrimSpace(line)
		for _, f := range forbidden {
			if dep == f || strings.HasPrefix(dep, f+"/") {
				bad = append(bad, dep)
			}
		}
	}
	if len(bad) > 0 {
		sort.Strings(bad)
		fmt.Fprintf(e.stderr, "x02: forbidden WASM deps: %s\n", strings.Join(bad, ", "))
		return 1
	}
	fmt.Fprintln(e.stdout, "x02: apic wasip1 dependency graph is pure (0 backend/*, 0 termui, 0 go/*, 0 template, 0 flag/slog, 0 net/http, 0 os/exec)")
	return 0
}

func (e *env) runX03(args []string) int {
	fs := flag.NewFlagSet("x03", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opts := bindOutputFlags(fs, e.dir)
	outRel := fs.String("wasm", filepath.Join(".cache", "exert", "bin", "apic.wasm"), "Output wasm artifact path")
	maxRaw := fs.Int64("max-raw", 6815744, "Maximum allowed raw wasm size in bytes (6.5 MiB)")
	maxGzip := fs.Int64("max-gzip", 1887437, "Maximum allowed gzip-9 wasm size in bytes (1.8 MiB)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	outAbs := *outRel
	if !filepath.IsAbs(outAbs) {
		outAbs = filepath.Join(opts.dir, outAbs)
	}
	if err := os.MkdirAll(filepath.Dir(outAbs), 0o750); err != nil {
		fmt.Fprintf(e.stderr, "x03: mkdir wasm out dir: %v\n", err)
		return 1
	}
	ctx := context.Background()
	if _, errOut, err := e.runner.Run(
		ctx, opts.dir, "env", "GOOS=wasip1", "GOARCH=wasm",
		"go", "build", "-trimpath", "-ldflags=-s -w", "-buildmode=c-shared", "-o", *outRel, "./cmd/apic",
	); err != nil {
		fmt.Fprintf(e.stderr, "x03: wasm build failed: %v\n%s\n", err, string(errOut))
		return 1
	}
	raw, err := os.ReadFile(outAbs)
	if err != nil {
		fmt.Fprintf(e.stderr, "x03: read wasm artifact: %v\n", err)
		return 1
	}
	var gzBuf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&gzBuf, gzip.BestCompression)
	if err != nil {
		fmt.Fprintf(e.stderr, "x03: init gzip: %v\n", err)
		return 1
	}
	if _, err := gz.Write(raw); err != nil {
		fmt.Fprintf(e.stderr, "x03: gzip write: %v\n", err)
		return 1
	}
	if err := gz.Close(); err != nil {
		fmt.Fprintf(e.stderr, "x03: gzip close: %v\n", err)
		return 1
	}
	rawSize := int64(len(raw))
	gzSize := int64(gzBuf.Len())
	if *maxRaw > 0 && rawSize > *maxRaw {
		fmt.Fprintf(e.stderr, "x03: raw wasm size %d B exceeds ceiling %d B\n", rawSize, *maxRaw)
		return 1
	}
	if *maxGzip > 0 && gzSize > *maxGzip {
		fmt.Fprintf(e.stderr, "x03: gzip-9 wasm size %d B exceeds ceiling %d B\n", gzSize, *maxGzip)
		return 1
	}
	fmt.Fprintf(e.stdout, "x03: apic.wasm ok (raw=%d B <= %d B, gzip9=%d B <= %d B)\n", rawSize, *maxRaw, gzSize, *maxGzip)
	return 0
}
