package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

var buildVersion = ""

type env struct {
	dir       string
	stdout    io.Writer
	stderr    io.Writer
	stdin     io.Reader
	runner    cmdRunner
	goVersion string
	ttyErr    bool
}

func defaultEnv() *env {
	return &env{
		dir:       ".",
		stdout:    os.Stdout,
		stderr:    os.Stderr,
		stdin:     os.Stdin,
		runner:    osRunner{},
		goVersion: runtime.Version(),
		ttyErr:    isTTY(os.Stderr),
	}
}

type outputOpts struct {
	dir   string
	out   string // table | md | log | json
	level string // debug | info | warn | error
	color string // auto | always | never
}

func bindOutputFlags(fs *flag.FlagSet, defaultDir string) *outputOpts {
	o := &outputOpts{}
	fs.StringVar(&o.dir, "dir", defaultDir, "Target repository root directory")
	fs.StringVar(&o.out, "out", "table", "Output format: table, md, log, or json")
	fs.StringVar(&o.level, "level", "info", "Log level: debug, info, warn, or error")
	fs.StringVar(&o.color, "color", "auto", "ANSI colors: auto, always, or never")
	return o
}

func (o *outputOpts) validate() error {
	v := strings.ToLower(strings.TrimSpace(o.out))
	if v == "markdown" {
		v = "md"
	}
	switch v {
	case "table", "md", "log", "json":
		o.out = v
		return nil
	default:
		return fmt.Errorf("invalid -out %q (valid: table, md, log, json)", o.out)
	}
}

func writeJSON(w io.Writer, colorMode string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if useColor(colorMode, w) {
		raw = colorizeJSON(raw)
	}
	_, err = w.Write(raw)
	return err
}

func colorizeJSON(src []byte) []byte {
	var b bytes.Buffer
	b.Grow(len(src) + len(src)/4)
	i := 0
	for i < len(src) {
		if src[i] == '"' {
			j := i + 1
			for j < len(src) {
				if src[j] == '\\' {
					j += 2
					continue
				}
				if src[j] == '"' {
					j++
					break
				}
				j++
			}
			k := j
			for k < len(src) && (src[k] == ' ' || src[k] == '\t') {
				k++
			}
			if k < len(src) && src[k] == ':' {
				b.WriteString(ansiCyan)
				b.Write(src[i:j])
				b.WriteString(ansiReset)
			} else {
				b.WriteString(ansiGreen)
				b.Write(src[i:j])
				b.WriteString(ansiReset)
			}
			i = j
			continue
		}
		if (src[i] >= '0' && src[i] <= '9') || src[i] == '-' {
			j := i + 1
			for j < len(src) && ((src[j] >= '0' && src[j] <= '9') || src[j] == '.' || src[j] == 'e' || src[j] == 'E' || src[j] == '+' || src[j] == '-') {
				j++
			}
			b.WriteString(ansiYellow)
			b.Write(src[i:j])
			b.WriteString(ansiReset)
			i = j
			continue
		}
		if bytes.HasPrefix(src[i:], []byte("true")) || bytes.HasPrefix(src[i:], []byte("null")) {
			b.WriteString(ansiBold)
			b.Write(src[i : i+4])
			b.WriteString(ansiReset)
			i += 4
			continue
		}
		if bytes.HasPrefix(src[i:], []byte("false")) {
			b.WriteString(ansiBold)
			b.Write(src[i : i+5])
			b.WriteString(ansiReset)
			i += 5
			continue
		}
		b.WriteByte(src[i])
		i++
	}
	return b.Bytes()
}

func main() {
	os.Exit(defaultEnv().run(os.Args[1:]))
}

func (e *env) run(args []string) int {
	if len(args) == 0 {
		e.usage()
		return 2
	}
	switch args[0] {
	case "doctor", "deps":
		return e.runDoctor(args[1:])
	case "check", "pre-commit":
		return e.runCheck(args[1:])
	case "hooks":
		return e.runHooks(args[1:])
	case "loc":
		return e.runLOC(args[1:])
	case "cover":
		return e.runCover(args[1:])
	case "bench":
		return e.runBench(args[1:])
	case "fuzz":
		return e.runFuzz(args[1:])
	case "all", "stats":
		return e.runAll(args[1:])
	case "x02":
		return e.runX02(args[1:])
	case "x03":
		return e.runX03(args[1:])
	case "x06":
		return e.runX06(args[1:])
	case "x07":
		return e.runX07(args[1:])
	case "examples":
		return e.runExamples(args[1:])
	case "corpus":
		return e.runCorpus(args[1:])
	case "docs":
		return e.runDocs(args[1:])
	case "version", "-v", "--version":
		info, ok := debug.ReadBuildInfo()
		fmt.Fprintln(e.stdout, formatVersion(info, ok, e.goVersion))
		return 0
	case "-h", "--help", "help":
		e.usage()
		return 0
	default:
		fmt.Fprintf(e.stderr, "rig: unknown subcommand %q\n", args[0])
		e.usage()
		return 2
	}
}

func (e *env) runAll(args []string) int {
	fs := flag.NewFlagSet("all", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opts := bindOutputFlags(fs, e.dir)
	pkgs := fs.String("pkgs", "./cmd/... ./internal/...", "Space-separated packages to measure coverage on")
	warnLOC := fs.Int("warn-loc", 450, "Warn/fail on files exceeding this LOC")
	warnCover := fs.Float64("warn-cover", 80.0, "Warn/fail on targets below this coverage %")
	minTotal := fs.Float64("min-total", 0.0, "Fail if total coverage % is below this threshold")
	failWarn := fs.Bool("fail-on-warn", false, "Exit non-zero on threshold warnings")
	failFast := fs.Bool("failfast", true, "Stop immediately if LOC gate fails before running coverage")
	timeout := fs.Duration("timeout", 60*time.Second, "Maximum execution time for coverage suite")
	tick := fs.Duration("tick", time.Second, "Heartbeat interval (0 to disable)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := opts.validate(); err != nil {
		fmt.Fprintln(e.stderr, err)
		return 2
	}

	locArgs := []string{
		"-dir", opts.dir, "-out", opts.out, "-level", opts.level, "-color", opts.color,
		"-tests=false",
		"-warn-loc", fmt.Sprintf("%d", *warnLOC),
		fmt.Sprintf("-fail-on-warn=%t", *failWarn),
	}
	c1 := e.runLOC(locArgs)
	if c1 != 0 && *failFast {
		return c1
	}
	if opts.out == "table" || opts.out == "md" {
		fmt.Fprintln(e.stdout)
	}
	coverArgs := []string{
		"-dir", opts.dir, "-out", opts.out, "-level", opts.level, "-color", opts.color,
		"-by", "file",
		"-pkgs", *pkgs,
		"-warn-cover", fmt.Sprintf("%.1f", *warnCover),
		"-min-total", fmt.Sprintf("%.1f", *minTotal),
		"-timeout", timeout.String(),
		"-tick", tick.String(),
		fmt.Sprintf("-failfast=%t", *failFast),
		fmt.Sprintf("-fail-on-warn=%t", *failWarn),
	}
	c2 := e.runCover(coverArgs)
	if c1 != 0 {
		return c1
	}
	return c2
}

func readGoModInfo(dir string) (modPrefix, goVer string, directDeps int, err error) {
	raw, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return "", "", 0, err
	}
	inRequire := false
	for line := range strings.SplitSeq(string(raw), "\n") {
		var comment string
		if idx := strings.Index(line, "//"); idx >= 0 {
			comment = strings.TrimSpace(line[idx+2:])
			line = line[:idx]
		}
		isIndirect := comment == "indirect" || strings.HasPrefix(comment, "indirect ")
		s := strings.TrimSpace(line)
		switch {
		case s == "":
		case strings.HasPrefix(s, "module "):
			modPrefix = strings.TrimSpace(strings.TrimPrefix(s, "module ")) + "/"
		case strings.HasPrefix(s, "go "):
			goVer = strings.TrimSpace(strings.TrimPrefix(s, "go "))
		case strings.HasPrefix(s, "require (") || s == "require(":
			inRequire = true
		case inRequire && s == ")":
			inRequire = false
		case inRequire:
			if !isIndirect {
				directDeps++
			}
		case strings.HasPrefix(s, "require "):
			if !isIndirect {
				directDeps++
			}
		}
	}
	return modPrefix, goVer, directDeps, nil
}

func formatVersion(info *debug.BuildInfo, ok bool, fallbackGo string) string {
	ver := buildVersion
	goVer := fallbackGo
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
		return fmt.Sprintf("rig %s (%s, %s)", ver, rev, goVer)
	}
	return fmt.Sprintf("rig %s (%s)", ver, goVer)
}

func (e *env) usage() {
	fmt.Fprintln(e.stderr, `Usage:
  tool doctor     [-dir=.] [-strict-go=true] [-lint-major=2] [-hooks=false] [-out=table|json]
  tool check      [-dir=.] [-all] [-fix] [-failfast=true] [-timeout=20s] [-max-deps=0] [-tidy=true] [-warn-loc=450] [-vet=true] [-lint=true] [-test=false]
  tool hooks      [-dir=.] [-install | -status]
  tool loc        [-dir=.] [-tests=false] [-warn-loc=450] [-top=20] [-out=table|md|log|json] [-fail-on-warn]
  tool cover      [-dir=.] [-profile=file] [-by=file|pkg|func] [-pkgs=...] [-failfast=true] [-timeout=60s] [-warn-cover=80] [-min-total=0] [-fail-on-warn]
  tool bench      [-dir=.] [-in=file|-] [-pkgs=...] [-timeout=60s] [-sort=ns|bytes|allocs] [-save=file] [-baseline=file] [-max-regress=0]
  tool fuzz       [-dir=.] [-time=5s] [-timeout=25s] [-failfast=true] [-list]
  tool all        [-dir=.] [-pkgs=...] [-failfast=true] [-timeout=60s] [-warn-loc=450] [-warn-cover=80] [-min-total=0] [-out=table|md|log|json] [-fail-on-warn]
  tool x02        [-dir=.]
  tool x03        [-dir=.] [-wasm=.cache/exert/bin/apic.wasm] [-max-raw=6815744] [-max-gzip=1887437]
  tool x06        [-dir=.]
  tool x07        [-dir=.]
  tool examples   [-dir=.]
  tool corpus    [-dir=.] [-cache=.cache/corpus] [-work=.cache/exert/tmp/corpus] [-refresh] [-keep] [-fetch-only] [all|petstore|stripe|github|openai|telegram|iccp]
  tool docs       [-dir=.] [-write | -check]
  tool version`)
}
