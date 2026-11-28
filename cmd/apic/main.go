package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	tgbot "github.com/gunawanwijaya/apic/internal/frontend/telegram/bot"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

// buildVersion may be overridden at link time via -ldflags "-X main.buildVersion=v0.4.0".
var buildVersion = ""

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 {
		writeUsage(stderr)
		return 2
	}
	switch args[0] {
	case "spec":
		if err := runSpec(args[1:], stdout); err != nil {
			fmt.Fprintf(stderr, "apic spec: %v\n", err)
			return 1
		}
	case "upgrade":
		if err := runUpgrade(args[1:], stdout); err != nil {
			fmt.Fprintf(stderr, "apic upgrade: %v\n", err)
			return 1
		}
	case "gen":
		if err := runGen(args[1:], stdout); err != nil {
			fmt.Fprintf(stderr, "apic gen: %v\n", err)
			return 1
		}
	case "diff":
		if err := runDiff(args[1:], stdout); err != nil {
			fmt.Fprintf(stderr, "apic diff: %v\n", err)
			return 1
		}
	case "version", "-v", "--version":
		info, ok := debug.ReadBuildInfo()
		fmt.Fprintln(stdout, formatVersion(info, ok))
	default:
		writeUsage(stderr)
		return 2
	}
	return 0
}

func runSpec(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("spec", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	format := fs.String("format", "telegram/bot", "Upstream spec format (telegram/bot)")
	in := fs.String("in", "https://core.telegram.org/bots/api.md", "Upstream URL or local shard directory")
	out := fs.String("out", "openapi.json", "Output OpenAPI JSON path")
	target := fs.String("target", "3.2", "Target OpenAPI version (3.2 or 3.1)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	switch *format {
	case "telegram/bot", "telegram-bot":
		bundle, err := tgbot.Load(context.Background(), *in)
		if err != nil {
			return err
		}
		doc, err := tgbot.Compile(bundle)
		if err != nil {
			return err
		}
		if err := openapi.ClampTarget(doc, *target); err != nil {
			return err
		}
		raw, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return err
		}
		raw = append(raw, '\n')
		if dir := filepath.Dir(*out); dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
		if err := os.WriteFile(*out, raw, 0o644); err != nil {
			return err
		}
		fmt.Fprintf(w, "compiled OpenAPI %s (%s %s): %d schemas, %d methods -> %s\n",
			doc.OpenAPI, doc.Info.Title, doc.Info.Version,
			len(doc.Components.Schemas), len(doc.Paths), *out)
		return nil
	default:
		return fmt.Errorf("unsupported -format %q", *format)
	}
}

func runUpgrade(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("upgrade", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	in := fs.String("in", "swagger.json", "Input Swagger 2.0 or OpenAPI 3.x JSON/YAML path")
	out := fs.String("out", "openapi.json", "Output OpenAPI JSON path")
	target := fs.String("target", "3.2", "Target OpenAPI version (3.2 or 3.1)")
	allowRemote := fs.Bool("allow-remote", false, "Allow fetching http:// and https:// external $ref documents")
	if err := fs.Parse(args); err != nil {
		return err
	}

	raw, err := os.ReadFile(*in)
	if err != nil {
		return err
	}
	upgraded, err := openapi.UpgradeBytes(raw, openapi.UpgradeOptions{
		Target:      *target,
		BaseDir:     filepath.Dir(*in),
		AllowRemote: *allowRemote,
	})
	if err != nil {
		return fmt.Errorf("upgrade %s: %w", *in, err)
	}
	if dir := filepath.Dir(*out); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(*out, upgraded, 0o644); err != nil {
		return err
	}
	var doc openapi.Document
	_ = json.Unmarshal(upgraded, &doc)
	fmt.Fprintf(w, "upgraded %s -> %s (OpenAPI %s)\n", *in, *out, doc.OpenAPI)
	return nil
}

func runGen(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("gen", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	in := fs.String("in", "openapi.json", "Input Swagger 2.0 or OpenAPI 3.x JSON/YAML path")
	out := fs.String("out", "apic_gen.go", "Output Go file path")
	pkg := fs.String("pkg", "sdk", "Target Go package name")
	components := fs.String("components", "", "Comma-separated optional layers: client,server,webhook, or none for contract-only (default: client,server,webhook)")
	methods := fs.String("methods", "", "Optional comma-separated operationIds to generate (tree-shakes unused schemas)")
	allowRemote := fs.Bool("allow-remote", false, "Allow fetching http:// and https:// external $ref documents")
	if err := fs.Parse(args); err != nil {
		return err
	}

	doc, err := readSpec(*in, *allowRemote)
	if err != nil {
		return err
	}

	compMap, err := parseComponents(*components)
	if err != nil {
		return err
	}

	var methodList []string
	if strings.TrimSpace(*methods) != "" {
		methodList = strings.Split(*methods, ",")
	}

	code, err := golang.Generate(doc, golang.Options{
		Package:    *pkg,
		Components: compMap,
		Methods:    methodList,
	})
	if err != nil {
		return err
	}
	if dir := filepath.Dir(*out); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(*out, code, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(w, "generated %s (package %s, %d bytes)\n", *out, *pkg, len(code))
	return nil
}

func runDiff(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	asJSON := fs.Bool("json", false, "Emit machine-readable JSON diff report")
	failOnBreaking := fs.Bool("fail-on-breaking", false, "Exit non-zero if any breaking change is detected")
	allowRemote := fs.Bool("allow-remote", false, "Allow fetching http:// and https:// external $ref documents")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 2 {
		return fmt.Errorf("usage: apic diff [-json] [-fail-on-breaking] [-allow-remote] <old.(json|yaml)> <new.(json|yaml)>")
	}

	oldDoc, err := readSpec(fs.Arg(0), *allowRemote)
	if err != nil {
		return err
	}
	newDoc, err := readSpec(fs.Arg(1), *allowRemote)
	if err != nil {
		return err
	}

	rep := openapi.Diff(oldDoc, newDoc)
	if *asJSON {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			return err
		}
	} else {
		if _, err := io.WriteString(w, rep.String()); err != nil {
			return err
		}
	}

	if *failOnBreaking && rep.HasBreaking() {
		return fmt.Errorf("detected %d breaking change(s)", rep.BreakingCount())
	}
	return nil
}

func readSpec(path string, allowRemote bool) (*openapi.Document, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	doc, err := openapi.ParseAndUpgrade(raw, openapi.UpgradeOptions{
		BaseDir:     filepath.Dir(path),
		AllowRemote: allowRemote,
	})
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return doc, nil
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
  apic spec    -format telegram/bot -in <url-or-dir> -out openapi.json [-target 3.2|3.1]
  apic upgrade -in <spec.json|yaml> -out openapi.json [-target 3.2|3.1] [-allow-remote]
  apic gen     -in <spec.json|yaml> -out apic_gen.go -pkg sdk [-components client,server,webhook|none] [-methods list] [-allow-remote]
  apic diff    [-json] [-fail-on-breaking] [-allow-remote] <old.json|yaml> <new.json|yaml>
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
	return out, nil
}
