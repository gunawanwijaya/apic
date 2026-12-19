//go:build !wasm

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
	"github.com/gunawanwijaya/apic/internal/termui"
	"github.com/gunawanwijaya/apic/internal/yaml"
)

// buildVersion may be overridden at link time via -ldflags "-X main.buildVersion=v0.7.1".
var buildVersion = ""

const maxRemoteToolOutput = 32 << 20

type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) < 1 {
		writeUsage(stderr)
		return 2
	}
	ui := termui.New(termui.Options{Writer: stderr})

	handleErr := func(cmd string, err error) int {
		var uErr usageError
		if errors.As(err, &uErr) {
			ui.Error(cmd+" usage error", slog.String("err", uErr.Error()))
			writeUsage(stderr)
			return 2
		}
		ui.Error(cmd+" failed", slog.Any("err", err))
		return 1
	}

	switch args[0] {
	case "convert":
		if err := runConvert(args[1:], stdin, stdout, stderr, ui); err != nil {
			return handleErr("apic convert", err)
		}
	case "generate":
		if err := runGenerate(args[1:], stdin, stdout, stderr, ui); err != nil {
			return handleErr("apic generate", err)
		}
	case "version", "-v", "--version":
		info, ok := debug.ReadBuildInfo()
		fmt.Fprintln(stdout, formatVersion(info, ok))
	case "-h", "--help", "help":
		writeUsage(stderr)
	default:
		writeUsage(stderr)
		return 2
	}
	return 0
}

func runConvert(args []string, stdin io.Reader, stdout, stderr io.Writer, ui *termui.UI) error {
	fs := flag.NewFlagSet("convert", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	to := fs.String("to", "", "Required target protocol@version (e.g. openapi@3.2, openapi@3.1)")
	in := fs.String("in", "", "Input spec path (omit or '-' for stdin)")
	out := fs.String("out", "", "Output path (.json, .yaml, .yml; omit or '-' for stdout)")
	remoteTool := fs.String("remote-tool", "", "Executable script/binary invoked as '<tool> <url>' for remote $ref fetching")
	cacheDir := fs.String("cache-dir", filepath.Join(".cache", "refs"), "Disk cache directory for remote $ref bodies")
	refresh := fs.Bool("refresh", false, "Bypass cached remote $ref bodies and re-fetch")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			writeUsage(stderr)
			return nil
		}
		return usageError{msg: err.Error()}
	}
	if fs.NArg() > 0 {
		return usageError{msg: fmt.Sprintf("unexpected positional arguments: %s", strings.Join(fs.Args(), " "))}
	}

	proto, ver, err := parseTargetToken(*to)
	if err != nil {
		return err
	}
	if proto != "openapi" {
		return fmt.Errorf("unsupported target protocol %q (supported: openapi)", proto)
	}
	wantYAML, err := resolveOutputYAML(*out, *in, nil)
	if err != nil {
		return err
	}
	fetcher, err := makeRemoteFetcher(*remoteTool)
	if err != nil {
		return err
	}

	raw, baseDir, err := readInput(*in, stdin)
	if err != nil {
		return err
	}
	if *out == "" || *out == "-" {
		wantYAML, _ = resolveOutputYAML(*out, *in, raw)
	}

	start := time.Now()
	upgraded, err := openapi.UpgradeBytes(raw, openapi.UpgradeOptions{
		Target:        ver,
		BaseDir:       baseDir,
		RemoteFetcher: fetcher,
		CacheDir:      *cacheDir,
		RefreshCache:  *refresh,
	})
	if err != nil {
		return fmt.Errorf("convert %s: %w", displayPath(*in, "stdin"), err)
	}

	payload := upgraded
	if wantYAML {
		payload, err = yaml.FromJSON(upgraded)
		if err != nil {
			return fmt.Errorf("emit YAML: %w", err)
		}
	}

	var hdr struct {
		OpenAPI string `json:"openapi"`
	}
	_ = json.Unmarshal(upgraded, &hdr)
	return writeOutput(*out, payload, stdout, func() {
		ui.Info("converted spec",
			slog.String("in", displayPath(*in, "stdin")),
			slog.String("out", displayPath(*out, "stdout")),
			slog.String("target", proto+"@"+hdr.OpenAPI),
			slog.Int("bytes", len(payload)),
			slog.String("elapsed", time.Since(start).Round(time.Millisecond).String()),
		)
	})
}

func runGenerate(args []string, stdin io.Reader, stdout, stderr io.Writer, ui *termui.UI) error {
	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	in := fs.String("in", "", "Input OpenAPI 3.2.x JSON/YAML path (omit or '-' for stdin)")
	out := fs.String("out", "", "Output Go file path (omit or '-' for stdout)")
	pkg := fs.String("pkg", "sdk", "Target Go package name")
	components := fs.String("components", "", "Comma-separated optional layers: client,server,webhook, or none for contract-only (default: client,server,webhook)")
	methods := fs.String("methods", "", "Optional comma-separated operationIds to generate (tree-shakes unused schemas)")
	remoteTool := fs.String("remote-tool", "", "Executable script/binary invoked as '<tool> <url>' for remote $ref fetching")
	cacheDir := fs.String("cache-dir", filepath.Join(".cache", "refs"), "Disk cache directory for remote $ref bodies")
	refresh := fs.Bool("refresh", false, "Bypass cached remote $ref bodies and re-fetch")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			writeUsage(stderr)
			return nil
		}
		return usageError{msg: err.Error()}
	}
	if fs.NArg() > 0 {
		return usageError{msg: fmt.Sprintf("unexpected positional arguments: %s", strings.Join(fs.Args(), " "))}
	}

	compMap, err := parseComponents(*components)
	if err != nil {
		return err
	}
	methodList, err := parseMethods(*methods)
	if err != nil {
		return err
	}
	fetcher, err := makeRemoteFetcher(*remoteTool)
	if err != nil {
		return err
	}

	raw, baseDir, err := readInput(*in, stdin)
	if err != nil {
		return err
	}

	start := time.Now()
	doc, err := openapi.ParseStrict32(raw, openapi.UpgradeOptions{
		BaseDir:       baseDir,
		RemoteFetcher: fetcher,
		CacheDir:      *cacheDir,
		RefreshCache:  *refresh,
	})
	if err != nil {
		return fmt.Errorf("parse %s: %w", displayPath(*in, "stdin"), err)
	}

	code, err := golang.Generate(doc, golang.Options{
		Package:    *pkg,
		Components: compMap,
		Methods:    methodList,
	})
	if err != nil {
		return err
	}

	return writeOutput(*out, code, stdout, func() {
		ui.Info("generated Go SDK",
			slog.String("out", displayPath(*out, "stdout")),
			slog.String("pkg", *pkg),
			slog.Int("bytes", len(code)),
			slog.String("elapsed", time.Since(start).Round(time.Millisecond).String()),
		)
	})
}

func parseTargetToken(raw string) (proto, ver string, err error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", "", usageError{msg: "missing required flag -to (e.g. -to openapi@3.2)"}
	}
	p, v, ok := strings.Cut(s, "@")
	if !ok || strings.TrimSpace(p) == "" || strings.TrimSpace(v) == "" {
		return "", "", usageError{msg: fmt.Sprintf("invalid -to %q (expected <protocol>@<version>, e.g. openapi@3.2)", raw)}
	}
	return strings.ToLower(strings.TrimSpace(p)), strings.TrimSpace(v), nil
}

func resolveOutputYAML(outPath, inPath string, raw []byte) (bool, error) {
	if outPath != "" && outPath != "-" {
		switch strings.ToLower(filepath.Ext(outPath)) {
		case ".json":
			return false, nil
		case ".yaml", ".yml":
			return true, nil
		default:
			return false, fmt.Errorf("unsupported output extension %q in %q (expected .json, .yaml, .yml, or stdout)", filepath.Ext(outPath), outPath)
		}
	}
	switch strings.ToLower(filepath.Ext(inPath)) {
	case ".json":
		return false, nil
	case ".yaml", ".yml":
		return true, nil
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 0 && trimmed[0] != '{' {
		return true, nil
	}
	return false, nil
}

func readInput(path string, stdin io.Reader) (raw []byte, baseDir string, err error) {
	if path == "" || path == "-" {
		raw, err = io.ReadAll(stdin)
		if err != nil {
			return nil, "", fmt.Errorf("read stdin: %w", err)
		}
		return raw, "", nil
	}
	// Open and stream-read once so process substitution paths like /dev/fd/63 work cleanly.
	f, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	raw, err = io.ReadAll(f)
	if err != nil {
		return nil, "", err
	}
	return raw, safeBaseDir(path), nil
}

func safeBaseDir(path string) string {
	cleaned := filepath.Clean(path)
	if strings.HasPrefix(cleaned, "/dev/fd") || strings.HasPrefix(cleaned, "/proc/") {
		return ""
	}
	return filepath.Dir(cleaned)
}

func writeOutput(outPath string, payload []byte, stdout io.Writer, onDone func()) error {
	if outPath == "" || outPath == "-" {
		if onDone != nil {
			onDone()
		}
		_, err := stdout.Write(payload)
		return err
	}
	if dir := filepath.Dir(outPath); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(outPath, payload, 0o600); err != nil {
		return err
	}
	if onDone != nil {
		onDone()
	}
	return nil
}

func makeRemoteFetcher(tool string) (func(ctx context.Context, rawURL string) ([]byte, error), error) {
	t := strings.TrimSpace(tool)
	if t == "" {
		return nil, nil
	}
	if strings.EqualFold(t, "builtin") {
		return nil, fmt.Errorf("-remote-tool builtin is not supported; pass an executable script such as -remote-tool ./examples/remote-ref/ref.sh")
	}
	return func(ctx context.Context, rawURL string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, t, rawURL)
		var outBuf, errBuf bytes.Buffer
		cmd.Stdout = &limitedBuffer{buf: &outBuf, limit: maxRemoteToolOutput + 1}
		cmd.Stderr = &errBuf
		if err := cmd.Run(); err != nil {
			msg := strings.TrimSpace(errBuf.String())
			if msg != "" {
				return nil, fmt.Errorf("remote tool %q failed for %q: %w (%s)", t, rawURL, err, msg)
			}
			return nil, fmt.Errorf("remote tool %q failed for %q: %w", t, rawURL, err)
		}
		return outBuf.Bytes(), nil
	}, nil
}

type limitedBuffer struct {
	buf   *bytes.Buffer
	limit int
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	rem := l.limit - l.buf.Len()
	if rem <= 0 {
		return len(p), nil
	}
	if len(p) > rem {
		_, _ = l.buf.Write(p[:rem])
		return len(p), nil
	}
	return l.buf.Write(p)
}

func displayPath(p, fallback string) string {
	if p == "" || p == "-" {
		return fallback
	}
	return p
}

func formatVersion(info *debug.BuildInfo, ok bool) string {
	ver := buildVersion
	goVer := runtime.Version()
	var rev string
	var dirty bool

	if ok && info != nil {
		if ver == "" && info.Main.Version != "" && info.Main.Version != "(devel)" {
			ver = info.Main.Version
		}
		if info.GoVersion != "" {
			goVer = info.GoVersion
		}
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				rev = s.Value
				if len(rev) > 12 {
					rev = rev[:12]
				}
			case "vcs.modified":
				dirty = s.Value == "true"
			}
		}
	}
	if ver == "" {
		ver = "dev"
	}
	if rev != "" {
		if dirty {
			rev += "-dirty"
		}
		return fmt.Sprintf("apic %s (%s, %s)", ver, rev, goVer)
	}
	return fmt.Sprintf("apic %s (%s)", ver, goVer)
}

func writeUsage(w io.Writer) {
	fmt.Fprintln(w, `Usage:
  apic convert  -to <protocol>@<version> [-in <spec.json|yaml|->] [-out <spec.json|yaml|->] [-remote-tool ./examples/remote-ref/ref.sh] [-cache-dir .cache/refs] [-refresh]
  apic generate [-in <openapi-3.2.json|yaml|->] [-out <apic_gen.go|->] [-pkg sdk] [-components client,server,webhook|none] [-methods list] [-remote-tool ./examples/remote-ref/ref.sh]
  apic version`)
}

func parseComponents(raw string) (map[string]bool, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	if trimmed == "none" {
		return map[string]bool{"none": true}, nil
	}
	out := make(map[string]bool)
	for _, part := range strings.Split(trimmed, ",") {
		switch p := strings.TrimSpace(part); p {
		case "":
		case "client", "server", "webhook":
			out[p] = true
		case "none":
			return nil, fmt.Errorf("cannot combine %q with other components", "none")
		default:
			return nil, fmt.Errorf("unknown component %q (valid: client, server, webhook, none)", p)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("empty -components value %q (valid: client, server, webhook, none)", raw)
	}
	return out, nil
}

func parseMethods(raw string) ([]string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	var out []string
	seen := make(map[string]bool)
	for _, part := range strings.Split(trimmed, ",") {
		m := strings.TrimSpace(part)
		if m == "" {
			continue
		}
		if !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("empty -methods value %q", raw)
	}
	return out, nil
}
