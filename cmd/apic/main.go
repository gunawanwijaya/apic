package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	tgbot "github.com/gunawanwijaya/apic/internal/frontend/telegram/bot"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "spec":
		if err := runSpec(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "apic spec: %v\n", err)
			os.Exit(1)
		}
	case "gen":
		if err := runGen(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "apic gen: %v\n", err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func runSpec(args []string) error {
	fs := flag.NewFlagSet("spec", flag.ContinueOnError)
	format := fs.String("format", "telegram/bot", "Upstream spec format (telegram/bot)")
	in := fs.String("in", "https://core.telegram.org/bots/api.md", "Upstream URL or local shard directory")
	out := fs.String("out", "openapi.json", "Output OpenAPI 3.1.0 JSON path")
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
		fmt.Printf("compiled OpenAPI %s (%s %s): %d schemas, %d methods -> %s\n",
			doc.OpenAPI, doc.Info.Title, doc.Info.Version,
			len(doc.Components.Schemas), len(doc.Paths), *out)
		return nil
	default:
		return fmt.Errorf("unsupported -format %q", *format)
	}
}

func runGen(args []string) error {
	fs := flag.NewFlagSet("gen", flag.ContinueOnError)
	in := fs.String("in", "openapi.json", "Input OpenAPI 3.1.0 JSON path")
	out := fs.String("out", "apic_gen.go", "Output Go file path")
	pkg := fs.String("pkg", "tgbot", "Target Go package name")
	components := fs.String("components", "", "comma-separated optional layers: client,server,webhook, or none for contract-only (default: client,server,webhook)")
	methods := fs.String("methods", "", "Optional comma-separated operationIds to generate (tree-shakes unused schemas)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	raw, err := os.ReadFile(*in)
	if err != nil {
		return err
	}
	var doc openapi.Document
	if err := json.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("parse %s: %w", *in, err)
	}

	compMap := make(map[string]bool)
	for _, c := range strings.Split(*components, ",") {
		if t := strings.TrimSpace(c); t != "" {
			compMap[t] = true
		}
	}

	var methodList []string
	if strings.TrimSpace(*methods) != "" {
		methodList = strings.Split(*methods, ",")
	}

	code, err := golang.Generate(&doc, golang.Options{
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
	fmt.Printf("generated %s (package %s, %d bytes)\n", *out, *pkg, len(code))
	return nil
}

func usage() {
	fmt.Fprintln(os.Stderr, `Usage:
  apic spec -format telegram/bot -in <url-or-dir> -out openapi.json
  apic gen  -in openapi.json -out tgbot_gen.go -pkg tgbot -components types,client,server,webhook`)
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
		default:
			return nil, fmt.Errorf("unknown component %q (valid: client, server, webhook, none)", p)
		}
	}
	return out, nil
}
