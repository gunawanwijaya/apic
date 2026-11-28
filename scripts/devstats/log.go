package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const (
	ansiReset  = "\033[0m"
	ansiDim    = "\033[2m"
	ansiRed    = "\033[31m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiCyan   = "\033[36m"
	ansiBold   = "\033[1m"
)

type colorHandler struct {
	mu    *sync.Mutex
	w     io.Writer
	level slog.Level
	color bool
	attrs []slog.Attr
	group string
}

func newLogger(levelStr, colorMode string, w io.Writer) *slog.Logger {
	return slog.New(&colorHandler{
		mu:    &sync.Mutex{},
		w:     w,
		level: parseLevel(levelStr),
		color: useColor(colorMode, w),
	})
}

func parseLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func useColor(mode string, w io.Writer) bool {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "always", "true", "on":
		return true
	case "never", "false", "off":
		return false
	default:
		if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
			return false
		}
		f, ok := w.(*os.File)
		if !ok {
			return false
		}
		fi, err := f.Stat()
		return err == nil && (fi.Mode()&os.ModeCharDevice) != 0
	}
}

func (h *colorHandler) Enabled(_ context.Context, lvl slog.Level) bool {
	return lvl >= h.level
}

func (h *colorHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	cp := *h
	cp.attrs = append(append([]slog.Attr(nil), h.attrs...), attrs...)
	return &cp
}

func (h *colorHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	cp := *h
	if cp.group == "" {
		cp.group = name
	} else {
		cp.group += "." + name
	}
	return &cp
}

func (h *colorHandler) Handle(_ context.Context, r slog.Record) error {
	var b bytes.Buffer

	lvlLabel, lvlColor := "INFO ", ansiCyan
	switch {
	case r.Level < slog.LevelInfo:
		lvlLabel, lvlColor = "DEBUG", ansiDim
	case r.Level >= slog.LevelError:
		lvlLabel, lvlColor = "ERROR", ansiRed+ansiBold
	case r.Level >= slog.LevelWarn:
		lvlLabel, lvlColor = "WARN ", ansiYellow+ansiBold
	}

	if h.color {
		fmt.Fprintf(&b, "%s%s%s %s", lvlColor, lvlLabel, ansiReset, r.Message)
	} else {
		fmt.Fprintf(&b, "%s %s", lvlLabel, r.Message)
	}

	writeAttr := func(a slog.Attr) {
		a.Value = a.Value.Resolve()
		if a.Equal(slog.Attr{}) {
			return
		}
		k := a.Key
		if h.group != "" {
			k = h.group + "." + k
		}
		v := formatAttrVal(a.Value)
		if h.color {
			fmt.Fprintf(&b, " %s%s=%s%s", ansiDim, k, ansiReset, v)
		} else {
			fmt.Fprintf(&b, " %s=%s", k, v)
		}
	}

	for _, a := range h.attrs {
		writeAttr(a)
	}
	r.Attrs(func(a slog.Attr) bool {
		writeAttr(a)
		return true
	})
	b.WriteByte('\n')

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := h.w.Write(b.Bytes())
	return err
}

func formatAttrVal(v slog.Value) string {
	switch v.Kind() {
	case slog.KindFloat64:
		return fmt.Sprintf("%.2f", v.Float64())
	case slog.KindString:
		s := v.String()
		if s == "" || strings.ContainsAny(s, " \t\n\"=") {
			return fmt.Sprintf("%q", s)
		}
		return s
	default:
		return v.String()
	}
}

func paint(colorOn bool, code, s string) string {
	if !colorOn {
		return s
	}
	return code + s + ansiReset
}

// runCmdWithTicker executes cmd while logging a periodic heartbeat when tick > 0.
func runCmdWithTicker(log *slog.Logger, task string, tick time.Duration, cmd *exec.Cmd) (stdout, stderr []byte, err error) {
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	start := time.Now()
	log.Info("starting "+task, slog.String("cmd", strings.Join(cmd.Args, " ")))
	if err := cmd.Start(); err != nil {
		return nil, nil, err
	}

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	var tickC <-chan time.Time
	if tick > 0 {
		ticker := time.NewTicker(tick)
		defer ticker.Stop()
		tickC = ticker.C
	}

	for {
		select {
		case err = <-done:
			elapsed := time.Since(start).Round(10 * time.Millisecond)
			if err != nil {
				log.Error(task+" failed", slog.String("elapsed", elapsed.String()), slog.Any("err", err))
			} else {
				log.Info(task+" finished", slog.String("elapsed", elapsed.String()))
			}
			return outBuf.Bytes(), errBuf.Bytes(), err
		case <-tickC:
			secs := max(int(time.Since(start).Round(time.Second).Seconds()), 1)
			unit := "secs"
			if secs == 1 {
				unit = "sec"
			}
			log.Info(fmt.Sprintf("waiting %d %s", secs, unit), slog.String("task", task))
		}
	}
}
