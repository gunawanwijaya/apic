//go:build ignore

package main

import (
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

type fileStat struct {
	path  string
	loc   int
	lines int
	words int
	bytes int
}

func main() {
	top := flag.Int("top", 20, "Number of largest files to display")
	warnLOC := flag.Int("warn-loc", 500, "Highlight non-test source files exceeding this non-blank LOC")
	includeTests := flag.Bool("tests", true, "Include *_test.go files in rankings")
	flag.Parse()

	var stats []fileStat
	var total fileStat

	_ = filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if name == ".git" || name == "dist" || name == "vendor" || name == "examples" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, ".tmpl") {
			return nil
		}
		if strings.HasSuffix(name, "_gen.go") || filepath.ToSlash(path) == "scripts/code_stats.go" {
			return nil
		}
		if !*includeTests && strings.HasSuffix(name, "_test.go") {
			return nil
		}

		raw, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		st := measure(filepath.ToSlash(path), raw)
		stats = append(stats, st)
		total.loc += st.loc
		total.lines += st.lines
		total.words += st.words
		total.bytes += st.bytes
		return nil
	})

	sort.Slice(stats, func(i, j int) bool {
		if stats[i].loc != stats[j].loc {
			return stats[i].loc > stats[j].loc
		}
		return stats[i].words > stats[j].words
	})

	limit := *top
	if limit > len(stats) {
		limit = len(stats)
	}

	fmt.Printf("\n%-4s  %7s  %7s  %8s  %-s\n", "RANK", "LOC", "LINES", "WORDS", "FILE")
	fmt.Printf("%-4s  %7s  %7s  %8s  %-s\n", "----", "-------", "-------", "--------", strings.Repeat("-", 48))
	for i := 0; i < limit; i++ {
		s := stats[i]
		flagMark := ""
		if !strings.HasSuffix(s.path, "_test.go") && s.loc >= *warnLOC {
			flagMark = "  <-- [split candidate]"
		}
		fmt.Printf("#%-3d  %7d  %7d  %8d  %s%s\n", i+1, s.loc, s.lines, s.words, s.path, flagMark)
	}
	fmt.Printf("%-4s  %7d  %7d  %8d  TOTAL (%d compiler & template files)\n\n",
		"SUM", total.loc, total.lines, total.words, len(stats))
}

func measure(path string, raw []byte) fileStat {
	lines := bytes.Split(raw, []byte{'\n'})
	if len(lines) > 0 && len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}
	loc := 0
	for _, ln := range lines {
		t := bytes.TrimSpace(ln)
		if len(t) == 0 || bytes.HasPrefix(t, []byte("//")) {
			continue
		}
		loc++
	}
	words := 0
	inWord := false
	for _, r := range string(raw) {
		if unicode.IsSpace(r) {
			inWord = false
		} else if !inWord {
			inWord = true
			words++
		}
	}
	return fileStat{
		path:  path,
		loc:   loc,
		lines: len(lines),
		words: words,
		bytes: len(raw),
	}
}
