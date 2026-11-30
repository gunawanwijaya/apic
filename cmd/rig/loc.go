package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type locRow struct {
	Rank  int    `json:"rank"`
	Path  string `json:"file"`
	LOC   int    `json:"loc"`
	Lines int    `json:"lines"`
	Words int    `json:"words"`
	Warn  bool   `json:"warn,omitempty"`
}

type locReport struct {
	Files      int      `json:"files"`
	TotalLOC   int      `json:"total_loc"`
	TotalLines int      `json:"total_lines"`
	TotalWords int      `json:"total_words"`
	WarnLimit  int      `json:"warn_loc"`
	Warnings   int      `json:"warnings"`
	Rows       []locRow `json:"rows"`
}

func (e *env) runLOC(args []string) int {
	fsFlag := flag.NewFlagSet("loc", flag.ContinueOnError)
	fsFlag.SetOutput(io.Discard)
	opts := bindOutputFlags(fsFlag, e.dir)
	root := fsFlag.String("root", "", "Alias for -dir")
	includeTests := fsFlag.Bool("tests", false, "Include *_test.go files")
	warnLOC := fsFlag.Int("warn-loc", 450, "Flag files above this LOC as split candidates")
	top := fsFlag.Int("top", 20, "Maximum ranked rows to print (0 = all)")
	failWarn := fsFlag.Bool("fail-on-warn", false, "Exit non-zero if any file exceeds -warn-loc")
	if err := fsFlag.Parse(args); err != nil {
		return 2
	}
	if err := opts.validate(); err != nil {
		fmt.Fprintln(e.stderr, err)
		return 2
	}
	scanDir := opts.dir
	if *root != "" {
		scanDir = *root
	}

	log := newLogger(opts.level, opts.color, opts.out, e.stderr)
	rows, err := collectLOC(scanDir, *includeTests)
	if err != nil {
		log.Error("loc scan failed", slog.Any("err", err))
		return 1
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].LOC != rows[j].LOC {
			return rows[i].LOC > rows[j].LOC
		}
		if rows[i].Lines != rows[j].Lines {
			return rows[i].Lines > rows[j].Lines
		}
		return rows[i].Path < rows[j].Path
	})

	var totalLOC, totalLines, totalWords, warnings int
	for i := range rows {
		rows[i].Rank = i + 1
		totalLOC += rows[i].LOC
		totalLines += rows[i].Lines
		totalWords += rows[i].Words
		if *warnLOC > 0 && rows[i].LOC > *warnLOC {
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
		rep := locReport{
			Files: len(rows), TotalLOC: totalLOC, TotalLines: totalLines, TotalWords: totalWords,
			WarnLimit: *warnLOC, Warnings: warnings, Rows: shown,
		}
		if err := writeJSON(e.stdout, opts.color, rep); err != nil {
			log.Error("write json failed", slog.Any("err", err))
			return 1
		}
	case "log":
		outLog := newLogger(opts.level, opts.color, "log", e.stdout)
		for _, r := range shown {
			attrs := []any{slog.Int("rank", r.Rank), slog.Int("loc", r.LOC), slog.Int("lines", r.Lines), slog.Int("words", r.Words), slog.String("file", r.Path)}
			if r.Warn {
				outLog.Warn("loc", append(attrs, slog.Int("limit", *warnLOC))...)
			} else {
				outLog.Info("loc", attrs...)
			}
		}
		outLog.Info("loc total", slog.Int("files", len(rows)), slog.Int("loc", totalLOC), slog.Int("warnings", warnings))
	case "md":
		fmt.Fprintln(e.stdout, "| Rank | LOC | Lines | Words | File |")
		fmt.Fprintln(e.stdout, "| :--- | --: | ----: | ----: | :--- |")
		for _, r := range shown {
			flagMark := ""
			if r.Warn {
				flagMark = " ⚠️"
			}
			fmt.Fprintf(e.stdout, "| #%d | %d | %d | %d | `%s`%s |\n", r.Rank, r.LOC, r.Lines, r.Words, r.Path, flagMark)
		}
		fmt.Fprintf(e.stdout, "| **SUM** | **%d** | **%d** | **%d** | **TOTAL (%d files)** |\n", totalLOC, totalLines, totalWords, len(rows))
	default:
		for _, r := range rows {
			if r.Warn {
				log.Warn("file exceeds LOC threshold", slog.String("file", r.Path), slog.Int("loc", r.LOC), slog.Int("limit", *warnLOC))
			}
		}
		colorOn := useColor(opts.color, e.stdout)
		fmt.Fprintf(e.stdout, "%-4s  %7s  %7s  %8s  %s\n", "RANK", "LOC", "LINES", "WORDS", "FILE")
		fmt.Fprintf(e.stdout, "%-4s  %7s  %7s  %8s  %s\n", "----", "-------", "-------", "--------", strings.Repeat("-", 48))
		for _, r := range shown {
			marker := ""
			if r.Warn {
				marker = paint(colorOn, ansiYellow+ansiBold, "  <-- [split candidate]")
			}
			fmt.Fprintf(e.stdout, "#%-3d  %7d  %7d  %8d  %s%s\n", r.Rank, r.LOC, r.Lines, r.Words, r.Path, marker)
		}
		fmt.Fprintf(e.stdout, "%-4s  %7d  %7d  %8d  TOTAL (%d files)\n", "SUM", totalLOC, totalLines, totalWords, len(rows))
		log.Info("loc summary", slog.Int("files", len(rows)), slog.Int("total_loc", totalLOC), slog.Int("warnings", warnings))
	}

	if *failWarn && warnings > 0 {
		return 1
	}
	return 0
}

func collectLOC(root string, includeTests bool) ([]locRow, error) {
	skipDirs := map[string]bool{
		".git": true, "bin": true, "tmp": true, "vendor": true,
		"testdata": true, "node_modules": true, "scripts": true, "examples": true,
	}
	var rows []locRow
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		name := d.Name()
		if d.IsDir() {
			if p != root && (skipDirs[name] || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		isGo := strings.HasSuffix(name, ".go")
		isTmpl := strings.HasSuffix(name, ".tmpl")
		if !isGo && !isTmpl {
			return nil
		}
		if strings.HasSuffix(name, "_gen.go") || strings.HasSuffix(name, "_gen_test.go") {
			return nil
		}
		if !includeTests && strings.HasSuffix(name, "_test.go") {
			return nil
		}
		row, err := countFileLOC(p, isGo)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err == nil {
			row.Path = filepath.ToSlash(rel)
		} else {
			row.Path = filepath.ToSlash(p)
		}
		rows = append(rows, row)
		return nil
	})
	return rows, err
}

func countFileLOC(path string, isGo bool) (locRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return locRow{}, err
	}
	defer f.Close()

	var r locRow
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	inBlockComment := false
	for sc.Scan() {
		line := sc.Text()
		r.Lines++
		r.Words += len(strings.Fields(line))
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if isGo {
			if inBlockComment {
				if idx := strings.Index(trimmed, "*/"); idx >= 0 {
					inBlockComment = false
					trimmed = strings.TrimSpace(trimmed[idx+2:])
					if trimmed == "" {
						continue
					}
				} else {
					continue
				}
			}
			if strings.HasPrefix(trimmed, "//") {
				continue
			}
			if strings.HasPrefix(trimmed, "/*") {
				if idx := strings.Index(trimmed[2:], "*/"); idx >= 0 {
					rem := strings.TrimSpace(trimmed[idx+4:])
					if rem == "" {
						continue
					}
				} else {
					inBlockComment = true
					continue
				}
			}
		}
		r.LOC++
	}
	return r, sc.Err()
}
