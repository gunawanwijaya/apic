//go:build !wasm

package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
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

const maxResolverOutput = 32 << 20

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
	resolverCmd := fs.String("resolver", "", "Executable script/binary invoked as '<resolver> <ref>' for all external $ref/import resolution")
	partial := fs.Bool("partial", false, "Allow partial compilation on missing external refs and prune tainted ops/schemas")
	graphOut := fs.String("graph", "", "Optional JSON output path for the failure-only dependency graph when -partial prunes broken refs")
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
	resolver, err := makeResolver(*resolverCmd)
	if err != nil {
		return err
	}

	raw, err := readInput(*in, stdin)
	if err != nil {
		return err
	}
	if *out == "" || *out == "-" {
		wantYAML, _ = resolveOutputYAML(*out, *in, raw)
	}

	start := time.Now()
	res, err := openapi.UpgradeBytesWithReport(raw, openapi.UpgradeOptions{
		Target:   ver,
		Resolver: resolver,
		Partial:  *partial,
	})
	if err != nil {
		return fmt.Errorf("convert %s: %w", displayPath(*in, "stdin"), err)
	}
	upgraded := res.Spec
	if res.Graph != nil {
		ui.Warn("partial spec compiled with missing refs",
			slog.Int("missing", len(res.Graph.Missing)),
			slog.Int("failed_nodes", len(res.Graph.Nodes)),
		)
		if strings.TrimSpace(*graphOut) != "" {
			gb, gErr := json.MarshalIndent(res.Graph, "", "  ")
			if gErr != nil {
				return fmt.Errorf("marshal dependency graph: %w", gErr)
			}
			if wErr := writeOutput(*graphOut, append(gb, '\n'), stdout, nil); wErr != nil {
				return fmt.Errorf("write graph %s: %w", *graphOut, wErr)
			}
		}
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
	resolverCmd := fs.String("resolver", "", "Executable script/binary invoked as '<resolver> <ref>' for all external $ref/import resolution")
	partial := fs.Bool("partial", false, "Allow partial compilation on missing external refs and prune tainted ops/schemas")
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
	resolver, err := makeResolver(*resolverCmd)
	if err != nil {
		return err
	}

	raw, err := readInput(*in, stdin)
	if err != nil {
		return err
	}

	start := time.Now()
	doc, err := openapi.ParseStrict32(raw, openapi.UpgradeOptions{
		Resolver: resolver,
		Partial:  *partial,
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
