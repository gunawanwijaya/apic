package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"log/slog"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type fuzzTarget struct {
	Pkg  string `json:"pkg"`
	Name string `json:"name"`
}

func (e *env) runFuzz(args []string) int {
	fsFlag := flag.NewFlagSet("fuzz", flag.ContinueOnError)
	fsFlag.SetOutput(io.Discard)
	opts := bindOutputFlags(fsFlag, e.dir)
	fuzzTime := fsFlag.Duration("time", 5*time.Second, "Fuzz duration per discovered Fuzz* target")
	timeout := fsFlag.Duration("timeout", 45*time.Second, "Hard timeout per fuzz target including seed corpus")
	failFast := fsFlag.Bool("failfast", true, "Stop on first failing fuzz target")
	listOnly := fsFlag.Bool("list", false, "Only list discovered Fuzz* targets without running them")
	tick := fsFlag.Duration("tick", 500*time.Millisecond, "Heartbeat interval while fuzzing (0 to disable)")
	if err := fsFlag.Parse(args); err != nil {
		return 2
	}
	if err := opts.validate(); err != nil {
		fmt.Fprintln(e.stderr, err)
		return 2
	}

	log := newLogger(opts.level, opts.color, opts.out, e.stderr)
	targets, err := discoverFuzzTargets(opts.dir)
	if err != nil {
		log.Error("discover fuzz targets failed", slog.Any("err", err))
		return 1
	}

	if *listOnly {
		if opts.out == "json" {
			_ = writeJSON(e.stdout, opts.color, targets)
			return 0
		}
		for _, t := range targets {
			fmt.Fprintf(e.stdout, "%s %s\n", t.Pkg, t.Name)
		}
		return 0
	}

	if len(targets) == 0 {
		log.Info("no Fuzz* targets found")
		return 0
	}

	failed := false
	for _, t := range targets {
		task := fmt.Sprintf("fuzz %s (%s)", t.Name, t.Pkg)
		cmdArgs := []string{"test", "-parallel=4", "-run=^$"}
		if *failFast {
			cmdArgs = append(cmdArgs, "-failfast")
		}
		cmdArgs = append(cmdArgs, fmt.Sprintf("-fuzz=^%s$", t.Name), "-fuzztime="+fuzzTime.String(), t.Pkg)
		stdout, stderr, err := e.execTask(log, opts.dir, task, *tick, *timeout, "go", cmdArgs...)
		if err != nil {
			fmt.Fprint(e.stderr, string(stdout))
			fmt.Fprint(e.stderr, string(stderr))
			failed = true
			if *failFast {
				return 1
			}
		}
	}
	if failed {
		return 1
	}
	log.Info("fuzz suite passed", slog.Int("targets", len(targets)), slog.String("fuzztime", fuzzTime.String()))
	return 0
}

func discoverFuzzTargets(root string) ([]fuzzTarget, error) {
	skipDirs := map[string]bool{
		".git": true, "bin": true, "tmp": true, "vendor": true,
		"testdata": true, "node_modules": true, "examples": true,
	}
	fset := token.NewFileSet()
	var out []fuzzTarget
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
		if !strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_gen_test.go") {
			return nil
		}
		fileAST, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			return err
		}
		relDir, err := filepath.Rel(root, filepath.Dir(p))
		if err != nil {
			relDir = filepath.Dir(p)
		}
		pkg := "./" + filepath.ToSlash(relDir)
		if relDir == "." {
			pkg = "."
		}
		for _, decl := range fileAST.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Fuzz") || fn.Name.Name == "Fuzz" {
				continue
			}
			if isFuzzSignature(fn.Type) {
				out = append(out, fuzzTarget{Pkg: pkg, Name: fn.Name.Name})
			}
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool {
		if out[i].Pkg != out[j].Pkg {
			return out[i].Pkg < out[j].Pkg
		}
		return out[i].Name < out[j].Name
	})
	return out, err
}

func isFuzzSignature(ft *ast.FuncType) bool {
	if ft == nil || ft.Params == nil || len(ft.Params.List) != 1 {
		return false
	}
	star, ok := ft.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	return ok && sel.Sel != nil && sel.Sel.Name == "F"
}
