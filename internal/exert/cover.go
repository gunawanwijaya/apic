package main

import (
	"bufio"
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type coverRow struct {
	Rank    int     `json:"rank"`
	Target  string  `json:"target"`
	Func    string  `json:"func,omitempty"`
	Pct     float64 `json:"cover_pct"`
	Covered int     `json:"covered,omitempty"`
	Missed  int     `json:"missed,omitempty"`
	Stmts   int     `json:"stmts,omitempty"`
	Warn    bool    `json:"warn,omitempty"`
}

type coverReport struct {
	By        string     `json:"by"`
	TotalPct  float64    `json:"total_pct"`
	Covered   int        `json:"covered,omitempty"`
	Missed    int        `json:"missed,omitempty"`
	Stmts     int        `json:"stmts,omitempty"`
	Targets   int        `json:"targets"`
	WarnCover float64    `json:"warn_cover"`
	Warnings  int        `json:"warnings"`
	Rows      []coverRow `json:"rows"`
}

type coverBlockKey struct {
	file string
	span string
}

type coverBlock struct {
	stmts int
	count int
}

func (e *env) runCover(args []string) int {
	fs := flag.NewFlagSet("cover", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opts := bindOutputFlags(fs, e.dir)
	profile := fs.String("profile", "", "Existing go test -coverprofile file (if empty, runs go test -race)")
	by := fs.String("by", "file", "Ranking granularity: file, pkg, or func")
	pkgs := fs.String("pkgs", "./cmd/... ./internal/...", "Space or comma-separated packages to test and measure")
	warnCover := fs.Float64("warn-cover", 80.0, "Warn on targets below this coverage %")
	minTotal := fs.Float64("min-total", 0.0, "Fail if overall coverage % is below this threshold")
	top := fs.Int("top", 25, "Maximum ranked rows to print (0 = all)")
	failWarn := fs.Bool("fail-on-warn", false, "Exit non-zero if any row is below -warn-cover")
	failFast := fs.Bool("failfast", true, "Pass -failfast to go test to stop on first test failure")
	timeout := fs.Duration("timeout", 60*time.Second, "Hard timeout for test suite execution (0 = unlimited)")
	race := fs.Bool("race", true, "Run tests with -race enabled")
	count := fs.Int("count", 0, "Pass -count=N to go test (e.g. -count=1 to bypass cache)")
	tick := fs.Duration("tick", 500*time.Millisecond, "Heartbeat interval while running tests (0 to disable)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := opts.validate(); err != nil {
		fmt.Fprintln(e.stderr, err)
		return 2
	}

	log := newLogger(opts.level, opts.color, opts.out, e.stderr)
	modPrefix, _, _, _ := readGoModInfo(opts.dir)

	profPath := *profile
	if profPath == "" {
		tmpDir, err := os.MkdirTemp("", "rig-cover-*")
		if err != nil {
			log.Error("create temp dir failed", slog.Any("err", err))
			return 1
		}
		defer func() { _ = os.RemoveAll(tmpDir) }()
		profPath = filepath.Join(tmpDir, "coverage.out")

		pkgList := splitPkgList(*pkgs)
		cmdArgs := []string{"test"}
		if *race {
			cmdArgs = append(cmdArgs, "-race")
		}
		if *failFast {
			cmdArgs = append(cmdArgs, "-failfast")
		}
		if *count > 0 {
			cmdArgs = append(cmdArgs, fmt.Sprintf("-count=%d", *count))
		}
		cmdArgs = append(cmdArgs,
			"-coverpkg="+strings.Join(pkgList, ","),
			"-coverprofile="+profPath,
		)
		cmdArgs = append(cmdArgs, pkgList...)
		stdout, stderr, err := e.execTask(log, opts.dir, "coverage test suite", *tick, *timeout, "go", cmdArgs...)
		if err != nil {
			fmt.Fprint(e.stderr, string(stdout))
			fmt.Fprint(e.stderr, string(stderr))
			return 1
		}
	}

	var rows []coverRow
	var totalCov, totalStmts int
	var totalPct float64
	var err error

	mode := strings.ToLower(strings.TrimSpace(*by))
	switch mode {
	case "file", "pkg":
		rows, totalCov, totalStmts, err = parseCoverProfile(profPath, modPrefix, mode == "pkg")
		if totalStmts > 0 {
			totalPct = 100.0 * float64(totalCov) / float64(totalStmts)
		}
	case "func":
		rows, totalPct, err = e.parseCoverFunc(opts.dir, profPath, modPrefix)
	default:
		log.Error("invalid -by mode", slog.String("by", *by), slog.String("valid", "file|pkg|func"))
		return 2
	}
	if err != nil {
		log.Error("parse coverage failed", slog.Any("err", err))
		return 1
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Pct != rows[j].Pct {
			return rows[i].Pct < rows[j].Pct
		}
		if rows[i].Missed != rows[j].Missed {
			return rows[i].Missed > rows[j].Missed
		}
		if rows[i].Target != rows[j].Target {
			return rows[i].Target < rows[j].Target
		}
		return rows[i].Func < rows[j].Func
	})

	warnings := 0
	for i := range rows {
		rows[i].Rank = i + 1
		if *warnCover > 0 && rows[i].Pct < *warnCover {
			rows[i].Warn = true
			warnings++
		}
	}

	limit := len(rows)
	if *top > 0 && *top < limit {
		limit = *top
	}
	shown := rows[:limit]

	switch opts.out {
	case "json":
		rep := coverReport{
			By: mode, TotalPct: totalPct, Covered: totalCov, Missed: totalStmts - totalCov,
			Stmts: totalStmts, Targets: len(rows), WarnCover: *warnCover, Warnings: warnings, Rows: shown,
		}
		if err := writeJSON(e.stdout, opts.color, rep); err != nil {
			log.Error("write json failed", slog.Any("err", err))
			return 1
		}
	case "log":
		outLog := newLogger(opts.level, opts.color, "log", e.stdout)
		for _, r := range shown {
			attrs := []any{slog.Int("rank", r.Rank), slog.Float64("cover_pct", r.Pct), slog.String("target", r.Target)}
			if r.Func != "" {
				attrs = append(attrs, slog.String("func", r.Func))
			} else {
				attrs = append(attrs, slog.Int("covered", r.Covered), slog.Int("missed", r.Missed), slog.Int("stmts", r.Stmts))
			}
			if r.Warn {
				outLog.Warn("cover", attrs...)
			} else {
				outLog.Info("cover", attrs...)
			}
		}
		outLog.Info("cover total", slog.String("by", mode), slog.Float64("total_pct", totalPct), slog.Int("targets", len(rows)), slog.Int("warnings", warnings))
	case "md":
		printCoverMarkdown(e.stdout, mode, shown, len(rows), totalPct, totalCov, totalStmts)
	default:
		for _, r := range rows {
			if r.Warn {
				attrs := []any{slog.String("target", r.Target), slog.Float64("cover_pct", r.Pct), slog.Float64("threshold", *warnCover)}
				if r.Func != "" {
					attrs = append(attrs, slog.String("func", r.Func))
				} else {
					attrs = append(attrs, slog.Int("missed", r.Missed), slog.Int("stmts", r.Stmts))
				}
				log.Warn("low coverage", attrs...)
			}
		}
		printCoverTable(e.stdout, mode, shown, len(rows), totalPct, totalCov, totalStmts, useColor(opts.color, e.stdout))
		log.Info("coverage summary", slog.String("by", mode), slog.Float64("total_pct", totalPct), slog.Int("targets", len(rows)), slog.Int("warnings", warnings))
	}

	if *minTotal > 0 && totalPct < *minTotal {
		log.Error("total coverage below minimum", slog.Float64("total_pct", totalPct), slog.Float64("min_total", *minTotal))
		return 1
	}
	if *failWarn && warnings > 0 {
		return 1
	}
	return 0
}

func splitPkgList(raw string) []string {
	return strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n'
	})
}

func printCoverMarkdown(w io.Writer, by string, shown []coverRow, totalRows int, totalPct float64, totalCov, totalStmts int) {
	if by == "func" {
		fmt.Fprintln(w, "| Rank | Cover | Function | Location |")
		fmt.Fprintln(w, "| :--- | ----: | :--- | :--- |")
		for _, r := range shown {
			fmt.Fprintf(w, "| #%d | %.1f%% | `%s` | `%s` |\n", r.Rank, r.Pct, r.Func, r.Target)
		}
		fmt.Fprintf(w, "| **ALL** | **%.1f%%** | **TOTAL (%d functions)** | |\n", totalPct, totalRows)
		return
	}
	hdr := "File"
	if by == "pkg" {
		hdr = "Package"
	}
	fmt.Fprintf(w, "| Rank | Cover | Covered | Missed | Stmts | %s |\n", hdr)
	fmt.Fprintln(w, "| :--- | ----: | ------: | -----: | ----: | :--- |")
	for _, r := range shown {
		mark := ""
		if r.Warn {
			mark = " ⚠️"
		}
		fmt.Fprintf(w, "| #%d | %.1f%% | %d | %d | %d | `%s`%s |\n", r.Rank, r.Pct, r.Covered, r.Missed, r.Stmts, r.Target, mark)
	}
	fmt.Fprintf(w, "| **ALL** | **%.1f%%** | **%d** | **%d** | **%d** | **TOTAL (%d %ss)** |\n", totalPct, totalCov, totalStmts-totalCov, totalStmts, totalRows, by)
}

func printCoverTable(w io.Writer, by string, shown []coverRow, totalRows int, totalPct float64, totalCov, totalStmts int, colorOn bool) {
	if by == "func" {
		fmt.Fprintf(w, "%-4s  %7s  %-34s  %s\n", "RANK", "COVER", "FUNC", "LOCATION")
		fmt.Fprintf(w, "%-4s  %7s  %-34s  %s\n", "----", "-------", strings.Repeat("-", 34), strings.Repeat("-", 44))
		for _, r := range shown {
			mark := ""
			if r.Warn {
				mark = paint(colorOn, ansiYellow+ansiBold, "  <-- [low cover]")
			}
			fmt.Fprintf(w, "#%-3d  %6.1f%%  %-34s  %s%s\n", r.Rank, r.Pct, r.Func, r.Target, mark)
		}
		fmt.Fprintf(w, "%-4s  %6.1f%%  TOTAL (%d functions)\n", "ALL", totalPct, totalRows)
		return
	}
	header := "FILE"
	if by == "pkg" {
		header = "PACKAGE"
	}
	fmt.Fprintf(w, "%-4s  %7s  %7s  %7s  %7s  %s\n", "RANK", "COVER", "COVERED", "MISSED", "STMTS", header)
	fmt.Fprintf(w, "%-4s  %7s  %7s  %7s  %7s  %s\n", "----", "-------", "-------", "-------", "-------", strings.Repeat("-", 44))
	for _, r := range shown {
		mark := ""
		if r.Warn {
			mark = paint(colorOn, ansiYellow+ansiBold, "  <-- [low cover]")
		}
		fmt.Fprintf(w, "#%-3d  %6.1f%%  %7d  %7d  %7d  %s%s\n", r.Rank, r.Pct, r.Covered, r.Missed, r.Stmts, r.Target, mark)
	}
	fmt.Fprintf(w, "%-4s  %6.1f%%  %7d  %7d  %7d  TOTAL (%d %ss)\n", "ALL", totalPct, totalCov, totalStmts-totalCov, totalStmts, totalRows, by)
}

func parseCoverProfile(profPath, modPrefix string, byPkg bool) ([]coverRow, int, int, error) {
	f, err := os.Open(profPath)
	if err != nil {
		return nil, 0, 0, err
	}
	defer f.Close()

	blocks := make(map[coverBlockKey]*coverBlock)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "mode:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 3 {
			continue
		}
		colon := strings.LastIndexByte(fields[0], ':')
		if colon <= 0 {
			continue
		}
		stmts, err1 := strconv.Atoi(fields[1])
		cnt, err2 := strconv.Atoi(fields[2])
		if err1 != nil || err2 != nil {
			continue
		}
		rel := strings.TrimPrefix(fields[0][:colon], modPrefix)
		key := coverBlockKey{file: rel, span: fields[0][colon+1:]}
		if b, ok := blocks[key]; ok {
			b.count += cnt
		} else {
			blocks[key] = &coverBlock{stmts: stmts, count: cnt}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, 0, 0, err
	}

	agg := make(map[string]*coverRow)
	var totalCov, totalStmts int
	for k, b := range blocks {
		target := k.file
		if byPkg {
			target = path.Dir(k.file)
		}
		r := agg[target]
		if r == nil {
			r = &coverRow{Target: target}
			agg[target] = r
		}
		r.Stmts += b.stmts
		totalStmts += b.stmts
		if b.count > 0 {
			r.Covered += b.stmts
			totalCov += b.stmts
		}
	}

	rows := make([]coverRow, 0, len(agg))
	for _, r := range agg {
		r.Missed = r.Stmts - r.Covered
		if r.Stmts > 0 {
			r.Pct = 100.0 * float64(r.Covered) / float64(r.Stmts)
		}
		rows = append(rows, *r)
	}
	return rows, totalCov, totalStmts, nil
}

func (e *env) parseCoverFunc(dir, profPath, modPrefix string) ([]coverRow, float64, error) {
	out, errOut, err := e.runner.Run(context.Background(), dir, "go", "tool", "cover", "-func="+profPath)
	if err != nil {
		return nil, 0, fmt.Errorf("go tool cover: %w\n%s%s", err, out, errOut)
	}

	var rows []coverRow
	var totalPct float64
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 3 {
			continue
		}
		pctStr := strings.TrimSuffix(fields[len(fields)-1], "%")
		pct, err := strconv.ParseFloat(pctStr, 64)
		if err != nil {
			continue
		}
		if fields[0] == "total:" {
			totalPct = pct
			continue
		}
		loc := strings.TrimPrefix(strings.TrimSuffix(fields[0], ":"), modPrefix)
		rows = append(rows, coverRow{Target: loc, Func: fields[1], Pct: pct})
	}
	return rows, totalPct, sc.Err()
}
