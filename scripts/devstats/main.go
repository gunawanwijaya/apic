package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
)

type outputOpts struct {
	out   string // table | log | json
	level string // debug | info | warn | error
	color string // auto | always | never
}

func bindOutputFlags(fs *flag.FlagSet) *outputOpts {
	o := &outputOpts{}
	fs.StringVar(&o.out, "out", "table", "Output format: table, log, or json")
	fs.StringVar(&o.level, "level", "info", "Log level: debug, info, warn, or error")
	fs.StringVar(&o.color, "color", "auto", "ANSI colors: auto, always, or never")
	return o
}

func (o *outputOpts) validate() error {
	switch strings.ToLower(strings.TrimSpace(o.out)) {
	case "table", "log", "json":
		o.out = strings.ToLower(strings.TrimSpace(o.out))
		return nil
	default:
		return fmt.Errorf("invalid -out %q (valid: table, log, json)", o.out)
	}
}

func writeJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		usage()
		return 2
	}
	switch args[0] {
	case "loc":
		return runLOC(args[1:])
	case "cover":
		return runCover(args[1:])
	case "bench":
		return runBench(args[1:])
	case "all":
		return runAll(args[1:])
	case "pre-commit":
		return runPreCommit(args[1:])
	case "-h", "--help", "help":
		usage()
		return 0
	default:
		fmt.Fprintf(os.Stderr, "devstats: unknown subcommand %q\n", args[0])
		usage()
		return 2
	}
}

func runAll(args []string) int {
	fs := flag.NewFlagSet("all", flag.ContinueOnError)
	opts := bindOutputFlags(fs)
	warnLOC := fs.Int("warn-loc", 450, "Warn on files exceeding this LOC")
	warnCover := fs.Float64("warn-cover", 80.0, "Warn on targets below this coverage %")
	minTotal := fs.Float64("min-total", 0.0, "Fail if total coverage % is below this threshold")
	failWarn := fs.Bool("fail-on-warn", false, "Exit non-zero on threshold warnings")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := opts.validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	locArgs := []string{
		"-out", opts.out, "-level", opts.level, "-color", opts.color,
		"-tests=false",
		"-warn-loc", fmt.Sprintf("%d", *warnLOC),
		fmt.Sprintf("-fail-on-warn=%t", *failWarn),
	}
	coverArgs := []string{
		"-out", opts.out, "-level", opts.level, "-color", opts.color,
		"-by", "file",
		"-warn-cover", fmt.Sprintf("%.1f", *warnCover),
		"-min-total", fmt.Sprintf("%.1f", *minTotal),
		fmt.Sprintf("-fail-on-warn=%t", *failWarn),
	}

	c1 := runLOC(locArgs)
	if opts.out == "table" {
		fmt.Println()
	}
	c2 := runCover(coverArgs)
	if c1 != 0 {
		return c1
	}
	return c2
}

func readModulePrefix() string {
	raw, err := os.ReadFile("go.mod")
	if err != nil {
		return ""
	}
	for line := range strings.SplitSeq(string(raw), "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.TrimSpace(rest) + "/"
		}
	}
	return ""
}

func usage() {
	fmt.Fprintln(os.Stderr, `Usage:
  go run ./scripts/devstats loc        [-tests=false] [-warn-loc=450] [-top=20] [-out=table|log|json] [-level=info] [-color=auto] [-fail-on-warn]
  go run ./scripts/devstats cover      [-profile=file] [-by=file|pkg|func] [-warn-cover=80] [-min-total=0] [-top=25] [-out=table|log|json] [-level=info] [-color=auto] [-fail-on-warn]
  go run ./scripts/devstats bench      [-in=file|-] [-pkgs=...] [-sort=ns|bytes|allocs] [-top=30] [-out=table|log|json] [-level=info] [-color=auto]
  go run ./scripts/devstats all        [-warn-loc=450] [-warn-cover=80] [-min-total=0] [-out=table|log|json] [-level=info] [-color=auto] [-fail-on-warn]
  go run ./scripts/devstats pre-commit [-install] [-all] [-fix] [-warn-loc=450] [-vet=true] [-lint=auto|always|never] [-test=false]`)
}
