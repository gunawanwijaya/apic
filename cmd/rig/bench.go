package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type benchRow struct {
	Rank     int     `json:"rank"`
	Name     string  `json:"benchmark"`
	Iters    int64   `json:"iters"`
	MsOp     float64 `json:"ms_op"`
	NsOp     float64 `json:"ns_op"`
	MBs      float64 `json:"mb_s,omitempty"`
	Bytes    int64   `json:"bytes_op"`
	Allocs   int64   `json:"allocs_op"`
	DeltaPct float64 `json:"delta_ns_pct,omitempty"`
	HasBase  bool    `json:"has_baseline,omitempty"`
}

type benchReport struct {
	Sort       string     `json:"sort"`
	Benchmarks int        `json:"benchmarks"`
	Rows       []benchRow `json:"rows"`
}

func (e *env) runBench(args []string) int {
	fs := flag.NewFlagSet("bench", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opts := bindOutputFlags(fs, e.dir)
	in := fs.String("in", "", "Benchmark output file ('-' for stdin; empty runs go test -bench)")
	pkgs := fs.String("pkgs", "./internal/yaml ./internal/openapi ./internal/backend/golang", "Space-separated packages to benchmark when -in is empty")
	sortBy := fs.String("sort", "ns", "Rank descending by: ns, bytes, or allocs")
	save := fs.String("save", "", "Optional path to save raw benchmark output for future -baseline comparisons")
	baseline := fs.String("baseline", "", "Optional baseline benchmark file to compute ns/op delta %")
	maxRegress := fs.Float64("max-regress", 0, "Fail if any benchmark ns/op regresses by more than this % vs -baseline (0 = disabled)")
	timeout := fs.Duration("timeout", 60*time.Second, "Maximum benchmark suite execution time")
	top := fs.Int("top", 30, "Maximum ranked rows to print (0 = all)")
	tick := fs.Duration("tick", 500*time.Millisecond, "Heartbeat interval while running benchmarks (0 to disable)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := opts.validate(); err != nil {
		fmt.Fprintln(e.stderr, err)
		return 2
	}

	log := newLogger(opts.level, opts.color, opts.out, e.stderr)
	var rawOut []byte
	switch *in {
	case "":
		pkgList := splitPkgList(*pkgs)
		cmdArgs := append([]string{"test", "-run=^$", "-bench=.", "-benchmem"}, pkgList...)
		stdout, stderr, err := e.execTask(log, opts.dir, "benchmark suite", *tick, *timeout, "go", cmdArgs...)
		if err != nil {
			fmt.Fprint(e.stderr, string(stdout))
			fmt.Fprint(e.stderr, string(stderr))
			return 1
		}
		rawOut = stdout
	case "-":
		var err error
		rawOut, err = io.ReadAll(e.stdin)
		if err != nil {
			log.Error("read stdin failed", slog.Any("err", err))
			return 1
		}
	default:
		var err error
		rawOut, err = os.ReadFile(*in)
		if err != nil {
			log.Error("open benchmark file failed", slog.Any("err", err))
			return 1
		}
	}

	if *save != "" {
		if err := os.WriteFile(*save, rawOut, 0o600); err != nil {
			log.Error("save benchmark output failed", slog.Any("err", err))
			return 1
		}
	}

	rows, err := parseBenchmarks(bytes.NewReader(rawOut))
	if err != nil {
		log.Error("parse benchmarks failed", slog.Any("err", err))
		return 1
	}

	var regressions int
	if *baseline != "" {
		baseRaw, err := os.ReadFile(*baseline)
		if err != nil {
			log.Error("open baseline failed", slog.Any("err", err))
			return 1
		}
		baseRows, err := parseBenchmarks(bytes.NewReader(baseRaw))
		if err != nil {
			log.Error("parse baseline failed", slog.Any("err", err))
			return 1
		}
		baseMap := make(map[string]float64, len(baseRows))
		for _, b := range baseRows {
			baseMap[b.Name] = b.NsOp
		}
		for i := range rows {
			if bNs, ok := baseMap[rows[i].Name]; ok && bNs > 0 {
				rows[i].HasBase = true
				rows[i].DeltaPct = 100.0 * (rows[i].NsOp - bNs) / bNs
				if *maxRegress > 0 && rows[i].DeltaPct > *maxRegress {
					regressions++
				}
			}
		}
	}

	sort.Slice(rows, func(i, j int) bool {
		switch *sortBy {
		case "bytes":
			if rows[i].Bytes != rows[j].Bytes {
				return rows[i].Bytes > rows[j].Bytes
			}
		case "allocs":
			if rows[i].Allocs != rows[j].Allocs {
				return rows[i].Allocs > rows[j].Allocs
			}
		default:
			if rows[i].NsOp != rows[j].NsOp {
				return rows[i].NsOp > rows[j].NsOp
			}
		}
		return rows[i].Name < rows[j].Name
	})

	for i := range rows {
		rows[i].Rank = i + 1
		rows[i].MsOp = rows[i].NsOp / 1e6
	}

	limit := len(rows)
	if *top > 0 && *top < limit {
		limit = *top
	}
	shown := rows[:limit]

	switch opts.out {
	case "json":
		if err := writeJSON(e.stdout, opts.color, benchReport{Sort: *sortBy, Benchmarks: len(rows), Rows: shown}); err != nil {
			log.Error("write json failed", slog.Any("err", err))
			return 1
		}
	case "log":
		outLog := newLogger(opts.level, opts.color, "log", e.stdout)
		for _, r := range shown {
			outLog.Info("bench", slog.Int("rank", r.Rank), slog.Float64("ms_op", r.MsOp), slog.Int64("bytes_op", r.Bytes), slog.Int64("allocs_op", r.Allocs), slog.String("benchmark", r.Name))
		}
		outLog.Info("bench total", slog.Int("benchmarks", len(rows)), slog.String("sort", *sortBy))
	default:
		fmt.Fprintf(e.stdout, "%-4s  %12s  %9s  %11s  %10s  %9s  %s\n", "RANK", "MS/OP", "MB/S", "B/OP", "ALLOCS/OP", "DELTA", "BENCHMARK")
		fmt.Fprintf(e.stdout, "%-4s  %12s  %9s  %11s  %10s  %9s  %s\n", "----", "------------", "---------", "-----------", "----------", "---------", strings.Repeat("-", 40))
		for _, r := range shown {
			mbs := "-"
			if r.MBs > 0 {
				mbs = fmt.Sprintf("%.2f", r.MBs)
			}
			delta := "-"
			if r.HasBase {
				delta = fmt.Sprintf("%+.1f%%", r.DeltaPct)
			}
			fmt.Fprintf(e.stdout, "#%-3d  %12.3f  %9s  %11d  %10d  %9s  %s\n", r.Rank, r.MsOp, mbs, r.Bytes, r.Allocs, delta, r.Name)
		}
		log.Info("benchmark summary", slog.Int("benchmarks", len(rows)), slog.String("sort", *sortBy))
	}

	if regressions > 0 {
		log.Error("benchmark regression threshold exceeded", slog.Int("regressions", regressions), slog.Float64("max_regress_pct", *maxRegress))
		return 1
	}
	return 0
}

func parseBenchmarks(r io.Reader) ([]benchRow, error) {
	var rows []benchRow
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 4 || !strings.HasPrefix(fields[0], "Benchmark") {
			continue
		}
		iters, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			continue
		}
		row := benchRow{Name: fields[0], Iters: iters}
		for i := 2; i+1 < len(fields); i += 2 {
			val, unit := fields[i], fields[i+1]
			switch unit {
			case "ns/op":
				row.NsOp, _ = strconv.ParseFloat(val, 64)
			case "MB/s":
				row.MBs, _ = strconv.ParseFloat(val, 64)
			case "B/op":
				row.Bytes, _ = strconv.ParseInt(val, 10, 64)
			case "allocs/op":
				row.Allocs, _ = strconv.ParseInt(val, 10, 64)
			}
		}
		rows = append(rows, row)
	}
	return rows, sc.Err()
}
