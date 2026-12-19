//go:build !wasm

package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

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
	case ".json", ".wsdl", ".xsd", ".xml":
		return false, nil
	case ".yaml", ".yml":
		return true, nil
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 0 && trimmed[0] != '{' && trimmed[0] != '<' {
		return true, nil
	}
	return false, nil
}

func readInput(path string, stdin io.Reader) ([]byte, error) {
	if path == "" || path == "-" {
		raw, err := io.ReadAll(stdin)
		if err != nil {
			return nil, fmt.Errorf("read stdin: %w", err)
		}
		return raw, nil
	}
	// Open and stream-read once so process substitution paths like /dev/fd/63 work cleanly.
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	return raw, nil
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

func makeResolver(tool string) (openapi.Resolver, error) {
	t := strings.TrimSpace(tool)
	if t == "" {
		return nil, nil
	}
	if strings.EqualFold(t, "builtin") {
		return nil, fmt.Errorf("-resolver builtin is not supported; pass an executable script such as -resolver ./examples/resolver/resolve.sh")
	}
	return func(ctx context.Context, target string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, t, target)
		var outBuf, errBuf bytes.Buffer
		cmd.Stdout = &limitedBuffer{buf: &outBuf, limit: maxResolverOutput + 1}
		cmd.Stderr = &errBuf
		if err := cmd.Run(); err != nil {
			msg := strings.TrimSpace(errBuf.String())
			if msg != "" {
				return nil, fmt.Errorf("resolver %q failed for %q: %w (%s)", t, target, err, msg)
			}
			return nil, fmt.Errorf("resolver %q failed for %q: %w", t, target, err)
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
  apic convert  -to <protocol>@<version> [-in <spec.json|yaml|wsdl|xsd|->] [-out <spec.json|yaml|->] [-resolver <cmd>] [-partial] [-graph <dag.json>]
  apic generate [-in <openapi-3.2.json|yaml|->] [-out <apic_gen.go|->] [-pkg sdk] [-components client,server,webhook|none] [-methods list] [-resolver <cmd>] [-partial]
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
