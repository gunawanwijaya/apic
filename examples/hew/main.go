package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	tgbot "github.com/gunawanwijaya/apic/examples/hew/internal/telegram/bot"
	"github.com/gunawanwijaya/apic/internal/openapi"
	"github.com/gunawanwijaya/apic/internal/termui"
	"github.com/gunawanwijaya/apic/internal/yaml"
)

var buildVersion = ""

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	ui := termui.New(termui.Options{Writer: stderr})
	if len(args) == 0 {
		writeUsage(stderr)
		return 2
	}
	switch args[0] {
	case "pull":
		if err := runPull(args[1:], stdout, ui); err != nil {
			ui.Error("hew pull failed", slog.Any("err", err))
			return 1
		}
	case "check":
		if err := runCheck(args[1:], stdout, ui); err != nil {
			ui.Error("hew check failed", slog.Any("err", err))
			return 1
		}
	case "snapshot":
		if err := runSnapshot(args[1:], ui); err != nil {
			ui.Error("hew snapshot failed", slog.Any("err", err))
			return 1
		}
	case "list":
		fmt.Fprintln(stdout, "telegram/bot\thttps://core.telegram.org/bots/api.md\tTelegram Bot API sharded Markdown adapter")
	case "version", "-v", "--version":
		info, ok := debug.ReadBuildInfo()
		fmt.Fprintln(stdout, formatVersion(info, ok))
	case "-h", "--help", "help":
		writeUsage(stderr)
	default:
		ui.Error("unknown subcommand", slog.String("cmd", args[0]))
		writeUsage(stderr)
		return 2
	}
	return 0
}

func splitAdapterArg(args []string) (adapter string, flagArgs []string, err error) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return "", nil, fmt.Errorf("missing adapter name (e.g. 'hew pull telegram/bot')")
	}
	return args[0], args[1:], nil
}

func runPull(args []string, stdout io.Writer, ui *termui.UI) error {
	adapter, rest, err := splitAdapterArg(args)
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet("pull", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	in := fs.String("in", "", "Upstream URL or local api@<version>.md file (defaults to adapter seed URL)")
	out := fs.String("out", "openapi.json", "Output path (.json, .yaml, .yml, or '-' for stdout JSON)")
	offline := fs.Bool("offline", false, "Compile from embedded api@<version>.md snapshot without network access")
	snapVer := fs.String("snapshot", "", "Specific Bot API version tag when using -offline (e.g. 10.5, default: latest)")
	timeout := fs.Duration("timeout", 60*time.Second, "Network crawl timeout")
	if err := fs.Parse(rest); err != nil {
		return err
	}
	if err := validateOutSpec(*out); err != nil {
		return err
	}
	if *snapVer != "" {
		*offline = true
	}

	taskLabel := "pulling " + adapter
	if *offline {
		taskLabel = "compiling snapshot " + adapter
	}
	start := time.Now()
	doc, err := termui.Spin(ui, taskLabel, termui.SpinOptions{
		Tick:    2 * time.Second,
		Timeout: *timeout,
	}, func() (*openapi.Document, error) {
		return compileAdapter(adapter, *in, *offline, *snapVer, *timeout)
	})
	if err != nil {
		return err
	}

	rawJSON, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	rawJSON = append(rawJSON, '\n')

	payload := rawJSON
	if isYAMLPath(*out) {
		payload, err = yaml.FromJSON(rawJSON)
		if err != nil {
			return err
		}
	}

	if *out == "-" {
		if _, err := stdout.Write(payload); err != nil {
			return err
		}
	} else {
		if dir := filepath.Dir(*out); dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
		if err := os.WriteFile(*out, payload, 0o600); err != nil {
			return err
		}
	}
	ui.Info("hewed OpenAPI spec",
		slog.String("openapi", doc.OpenAPI),
		slog.String("title", doc.Info.Title),
		slog.String("version", doc.Info.Version),
		slog.Int("schemas", len(doc.Components.Schemas)),
		slog.Int("methods", len(doc.Paths)),
		slog.String("out", *out),
		slog.String("elapsed", time.Since(start).Round(10*time.Millisecond).String()),
	)
	return nil
}

func runCheck(args []string, stdout io.Writer, ui *termui.UI) error {
	adapter, rest, err := splitAdapterArg(args)
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	in := fs.String("in", "", "Upstream URL or local api@<version>.md to compare against snapshot")
	snapVer := fs.String("snapshot", "", "Specific Bot API version tag for baseline (default: latest)")
	asJSON := fs.Bool("json", false, "Emit diff report as JSON")
	failBreaking := fs.Bool("fail-on-breaking", false, "Exit non-zero if upstream removed endpoints/fields vs snapshot")
	timeout := fs.Duration("timeout", 60*time.Second, "Network crawl timeout")
	if err := fs.Parse(rest); err != nil {
		return err
	}

	snapDoc, err := compileAdapter(adapter, "", true, *snapVer, *timeout)
	if err != nil {
		return fmt.Errorf("compile snapshot: %w", err)
	}
	liveDoc, err := termui.Spin(ui, "checking upstream "+adapter, termui.SpinOptions{
		Tick:    2 * time.Second,
		Timeout: *timeout,
	}, func() (*openapi.Document, error) {
		return compileAdapter(adapter, *in, false, "", *timeout)
	})
	if err != nil {
		return fmt.Errorf("compile upstream: %w", err)
	}

	rep := openapi.Diff(snapDoc, liveDoc)
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			return err
		}
	} else {
		_, _ = io.WriteString(stdout, rep.String())
	}
	ui.Info("checked upstream spec",
		slog.String("adapter", adapter),
		slog.String("snapshot", snapDoc.Info.Version),
		slog.String("live", liveDoc.Info.Version),
		slog.Int("breaking", rep.BreakingCount()),
	)

	if *failBreaking && rep.HasBreaking() {
		return fmt.Errorf("upstream drift detected: %d breaking change(s) vs snapshot", rep.BreakingCount())
	}
	return nil
}

func runSnapshot(args []string, ui *termui.UI) error {
	adapter, rest, err := splitAdapterArg(args)
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet("snapshot", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	in := fs.String("in", "", "Source URL or path (defaults to adapter seed URL)")
	out := fs.String("out", "", "Destination file path (defaults to examples/hew/internal/telegram/bot/snapshot/api@<version>.md)")
	timeout := fs.Duration("timeout", 60*time.Second, "Network crawl timeout")
	if err := fs.Parse(rest); err != nil {
		return err
	}
	if adapter != "telegram/bot" && adapter != "telegram-bot" {
		return fmt.Errorf("unsupported adapter %q", adapter)
	}
	src := *in
	if src == "" {
		src = tgbot.DefaultSeedURL
	}

	b, err := termui.Spin(ui, "snapshotting "+adapter, termui.SpinOptions{
		Tick:    2 * time.Second,
		Timeout: *timeout,
	}, func() (*tgbot.Bundle, error) {
		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		defer cancel()
		return tgbot.Load(ctx, src)
	})
	if err != nil {
		return err
	}
	doc, err := tgbot.Compile(b)
	if err != nil {
		return fmt.Errorf("validate snapshot compile: %w", err)
	}

	dest := *out
	if dest == "" {
		dest = filepath.Join("cmd", "hew", "internal", "telegram", "bot", "snapshot", fmt.Sprintf("api@%s.md", doc.Info.Version))
	}
	raw := tgbot.FormatSnapshotMarkdown(b)
	if dir := filepath.Dir(dest); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(dest, raw, 0o600); err != nil {
		return err
	}
	ui.Info("saved canonical snapshot",
		slog.String("title", doc.Info.Title),
		slog.String("version", doc.Info.Version),
		slog.Int("types", len(b.Types)),
		slog.Int("methods", len(b.Methods)),
		slog.String("sha256", b.SHA256()[:12]),
		slog.String("out", dest),
	)
	return nil
}

func compileAdapter(adapter, input string, offline bool, snapVer string, timeout time.Duration) (*openapi.Document, error) {
	switch adapter {
	case "telegram/bot", "telegram-bot":
		var b *tgbot.Bundle
		var err error
		if offline {
			b, _, err = tgbot.LoadSnapshot(snapVer)
		} else {
			if input == "" {
				input = tgbot.DefaultSeedURL
			}
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			b, err = tgbot.Load(ctx, input)
		}
		if err != nil {
			return nil, err
		}
		return tgbot.Compile(b)
	default:
		return nil, fmt.Errorf("unsupported adapter %q (run 'hew list')", adapter)
	}
}

func validateOutSpec(p string) error {
	if p == "-" {
		return nil
	}
	ext := strings.ToLower(filepath.Ext(p))
	switch ext {
	case ".json", ".yaml", ".yml":
		return nil
	default:
		return fmt.Errorf("unsupported output extension %q in %q (expected .json, .yaml, .yml, or '-')", ext, p)
	}
}

func isYAMLPath(p string) bool {
	ext := strings.ToLower(filepath.Ext(p))
	return ext == ".yaml" || ext == ".yml"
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
		return fmt.Sprintf("hew %s (%s, %s)", ver, rev, goVer)
	}
	return fmt.Sprintf("hew %s (%s)", ver, goVer)
}

func writeUsage(w io.Writer) {
	fmt.Fprintln(w, `Usage:
  hew pull <adapter>     [-in <url|api@10.5.md>] [-out <openapi.json|yaml|->] [-offline] [-snapshot=10.5]
  hew check <adapter>    [-in <url|api@10.5.md>] [-snapshot=10.5] [-json] [-fail-on-breaking]
  hew snapshot <adapter> [-in <url|dir>] [-out examples/hew/internal/telegram/bot/snapshot/api@<ver>.md]
  hew list
  hew version`)
}
