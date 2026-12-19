package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type doctorCheck struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

type doctorReport struct {
	OK     bool          `json:"ok"`
	Checks []doctorCheck `json:"checks"`
}

var lintVerRe = regexp.MustCompile(`version v?(\d+)\.(\d+)`)

func (e *env) runDoctor(args []string) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opts := bindOutputFlags(fs, e.dir)
	strictGo := fs.Bool("strict-go", true, "Require Go major.minor to satisfy go.mod minimum")
	lintMajor := fs.Int("lint-major", 2, "Required golangci-lint major version (0 to skip)")
	requireHooks := fs.Bool("hooks", false, "Require managed git pre-commit hook")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := opts.validate(); err != nil {
		fmt.Fprintln(e.stderr, err)
		return 2
	}

	log := newLogger(opts.level, opts.color, opts.out, e.stderr)
	rep := e.evaluateDoctor(opts.dir, *strictGo, *lintMajor, *requireHooks)

	if opts.out == "json" {
		if err := writeJSON(e.stdout, opts.color, rep); err != nil {
			log.Error("write json failed", slog.Any("err", err))
			return 1
		}
	} else {
		for _, c := range rep.Checks {
			if c.OK {
				log.Info("doctor ok", slog.String("check", c.Name), slog.String("detail", c.Detail))
			} else {
				log.Error("doctor failed", slog.String("check", c.Name), slog.String("detail", c.Detail))
			}
		}
	}
	if !rep.OK {
		return 1
	}
	return 0
}

func (e *env) evaluateDoctor(dir string, strictGo bool, lintMajor int, requireHooks bool) doctorReport {
	ctx := context.Background()
	var checks []doctorCheck
	allOK := true
	add := func(name string, ok bool, detail string) {
		if !ok {
			allOK = false
		}
		checks = append(checks, doctorCheck{Name: name, OK: ok, Detail: detail})
	}

	_, modGoVer, _, modErr := readGoModInfo(dir)
	wantMM := majorMinor(modGoVer)

	out, _, err := e.runner.Run(ctx, dir, "go", "env", "GOVERSION", "GOROOT")
	fields := strings.Fields(string(out))
	if err != nil || len(fields) < 2 {
		add("go", false, "go toolchain not runnable in PATH")
	} else {
		cliVer, goroot := strings.TrimPrefix(fields[0], "go"), fields[1]
		rtVer := strings.TrimPrefix(e.goVersion, "go")
		if modErr == nil && strictGo && wantMM != "" {
			if !versionAtLeast(cliVer, wantMM) || !versionAtLeast(rtVer, wantMM) {
				add("go", false, fmt.Sprintf("go.mod requires go >= %s (cli=%s runtime=%s)", wantMM, cliVer, rtVer))
			} else {
				add("go", true, "go"+cliVer)
			}
		} else {
			add("go", true, "go"+cliVer)
		}

		gorootFmt := filepath.Join(goroot, "bin", "gofmt")
		pathFmt, lookErr := e.runner.LookPath("gofmt")
		if lookErr != nil {
			add("gofmt", false, "gofmt not found in PATH")
		} else if evalSameFile(gorootFmt, pathFmt) {
			add("gofmt", true, pathFmt)
		} else {
			add("gofmt", false, fmt.Sprintf("PATH gofmt (%s) != GOROOT gofmt (%s)", pathFmt, gorootFmt))
		}
	}

	if lintMajor > 0 {
		lintBin, err := e.runner.LookPath("golangci-lint")
		if err != nil {
			add("golangci-lint", false, fmt.Sprintf("golangci-lint v%d.x required in PATH", lintMajor))
		} else {
			vOut, vErrOut, vErr := e.runner.Run(ctx, dir, lintBin, "--version")
			combined := strings.TrimSpace(string(vOut) + " " + string(vErrOut))
			if vErr != nil {
				add("golangci-lint", false, fmt.Sprintf("golangci-lint --version failed: %v", vErr))
			} else if maj, ok := parseLintMajor(combined); !ok || maj != lintMajor {
				add("golangci-lint", false, fmt.Sprintf("expected golangci-lint v%d.x, got %q", lintMajor, combined))
			} else {
				add("golangci-lint", true, combined)
			}
		}
	}

	if _, err := e.runner.LookPath("git"); err != nil {
		add("git", false, "git not found in PATH")
	} else if requireHooks {
		hookPath, ok := e.gitHookStatus(ctx, dir)
		if !ok {
			add("git-hooks", false, "managed pre-commit hook missing (run 'make hooks')")
		} else {
			add("git-hooks", true, hookPath)
		}
	} else {
		add("git", true, "available")
	}

	return doctorReport{OK: allOK, Checks: checks}
}

func majorMinor(v string) string {
	v = strings.TrimSpace(strings.TrimPrefix(v, "go"))
	parts := strings.Split(v, ".")
	if len(parts) >= 2 {
		return parts[0] + "." + parts[1]
	}
	return parts[0]
}

func parseMajorMinor(v string) (int, int, bool) {
	v = strings.TrimSpace(strings.TrimPrefix(v, "go"))
	parts := strings.Split(v, ".")
	if len(parts) < 2 {
		return 0, 0, false
	}
	maj, err1 := strconv.Atoi(parts[0])
	min, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return maj, min, true
}

func versionAtLeast(have, want string) bool {
	hMaj, hMin, ok1 := parseMajorMinor(have)
	wMaj, wMin, ok2 := parseMajorMinor(want)
	if !ok1 || !ok2 {
		return majorMinor(have) == majorMinor(want)
	}
	return hMaj > wMaj || (hMaj == wMaj && hMin >= wMin)
}

func parseLintMajor(s string) (int, bool) {
	m := lintVerRe.FindStringSubmatch(s)
	if len(m) < 2 {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
}

func evalSameFile(a, b string) bool {
	if filepath.Clean(a) == filepath.Clean(b) {
		return true
	}
	ra, err1 := filepath.EvalSymlinks(a)
	rb, err2 := filepath.EvalSymlinks(b)
	if err1 == nil && err2 == nil && ra == rb {
		return true
	}
	ia, err1 := os.Stat(a)
	ib, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(ia, ib)
}
