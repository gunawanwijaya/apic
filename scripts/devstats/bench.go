package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

type benchRow struct {
	Rank   int     `json:"rank"`
	Name   string  `json:"benchmark"`
	Iters  int64   `json:"iters"`
	MsOp   float64 `json:"ms_op"`
	NsOp   float64 `json:"ns_op"`
	MBs    float64 `json:"mb_s,omitempty"`
	Bytes  int64   `json:"bytes_op"`
	Allocs int64   `json:"allocs_op"`
}

type benchReport struct {
	Sort       string     `json:"sort"`
	Benchmarks int        `json:"benchmarks"`
	Rows       []benchRow `json:"rows"`
}

func runBench(args []string) int {
	fs := flag.NewFlagSet("bench", flag.ContinueOnError)
	opts := bindOutputFlags(fs)
	in := fs.String("in", "", "Benchmark output file ('-' for stdin; empty runs go test -bench)")
	pkgs := fs.String("pkgs", "./internal/yaml ./internal/openapi ./internal/backend/golang", "Space-separated packages to benchmark when -in is empty")
	sortBy := fs.String("sort", "ns", "Rank descending by: ns, bytes, or allocs")
	top := fs.Int("top", 30, "Maximum ranked rows to print (0 = all)")
	tick := fs.Duration("tick", time.Second, "Heartbeat interval while running benchmarks (0 to disable)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := opts.validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	log := newLogger(opts.level, opts.color, os.Stderr)
	var src io.Reader
	switch *in {
	case "":
		pkgList := strings.Fields(*pkgs)
		cmdArgs := append([]string{"test", "-run=^$", "-bench=.", "-benchmem"}, pkgList...)
		cmd := exec.Command("go", cmdArgs...)
		stdout, stderr, err := runCmdWithTicker(log, "benchmark suite", *tick, cmd)
		if err != nil {
			fmt.Fprint(os.Stderr, string(stdout))
			fmt.Fprint(os.Stderr, string(stderr))
			return 1
		}
		src = bytes.NewReader(stdout)
	case "-":
		src = os.Stdin
	default:
		f, err := os.Open(*in)
		if err != nil {
			log.Error("open benchmark file failed", slog.Any("err", err))
			return 1
		}
		defer f.Close()
		src = f
	}

	rows, err := parseBenchmarks(src)
	if err != nil {
		log.Error("parse benchmarks failed", slog.Any("err", err))
		return 1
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
		if err := writeJSON(benchReport{Sort: *sortBy, Benchmarks: len(rows), Rows: shown}); err != nil {
			log.Error("write json failed", slog.Any("err", err))
			return 1
		}
	case "log":
		outLog := newLogger(opts.level, opts.color, os.Stdout)
		for _, r := range shown {
			attrs := []any{
				slog.Int("rank", r.Rank),
				slog.Float64("ms_op", r.MsOp),
				slog.Int64("bytes_op", r.Bytes),
				slog.Int64("allocs_op", r.Allocs),
				slog.String("benchmark", r.Name),
			}
			if r.MBs > 0 {
				attrs = append(attrs, slog.Float64("mb_s", r.MBs))
			}
			outLog.Info("bench", attrs...)
		}
		outLog.Info("bench total", slog.Int("benchmarks", len(rows)), slog.String("sort", *sortBy))
	default:
		fmt.Printf("%-4s  %12s  %9s  %11s  %10s  %s\n", "RANK", "MS/OP", "MB/S", "B/OP", "ALLOCS/OP", "BENCHMARK")
		fmt.Printf("%-4s  %12s  %9s  %11s  %10s  %s\n", "----", "------------", "---------", "-----------", "----------", strings.Repeat("-", 40))
		for _, r := range shown {
			mbs := "-"
			if r.MBs > 0 {
				mbs = fmt.Sprintf("%.2f", r.MBs)
			}
			fmt.Printf("#%-3d  %12.3f  %9s  %11d  %10d  %s\n", r.Rank, r.MsOp, mbs, r.Bytes, r.Allocs, r.Name)
		}
		log.Info("benchmark summary", slog.Int("benchmarks", len(rows)), slog.String("sort", *sortBy))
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
