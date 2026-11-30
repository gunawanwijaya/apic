package termui

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	ANSIReset     = "\033[0m"
	ANSIBold      = "\033[1m"
	ANSIDim       = "\033[2m"
	ANSIRed       = "\033[31m"
	ANSIGreen     = "\033[32m"
	ANSIYellow    = "\033[33m"
	ANSICyan      = "\033[36m"
	ANSIClearLine = "\r\033[2K"
)

var brailleFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Options configures a terminal logger and spinner UI.
type Options struct {
	Writer    io.Writer // Destination stream (defaults to os.Stderr)
	Level     string    // "debug", "info" (default), "warn", "error"
	ColorMode string    // "auto" (default), "always", "never"
	Format    string    // "text" (default) or "json"
}

// UI coordinates structured slog output and 30fps inline TTY spinners on stderr.
type UI struct {
	mu     sync.Mutex
	w      io.Writer
	logger *slog.Logger
	tty    bool
	color  bool
}

// New constructs a unified terminal UI and structured *slog.Logger.
func New(opts Options) *UI {
	w := opts.Writer
	if w == nil {
		w = os.Stderr
	}
	lvl := ParseLevel(opts.Level)
	tty := IsTTY(w) && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"
	color := UseColor(opts.ColorMode, w)

	u := &UI{
		w:     w,
		tty:   tty && opts.Format != "json",
		color: color && opts.Format != "json",
	}
	if strings.EqualFold(strings.TrimSpace(opts.Format), "json") {
		u.logger = slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: lvl}))
		return u
	}
	u.logger = slog.New(&consoleHandler{
		ui:    u,
		level: lvl,
	})
	return u
}

// Logger returns the underlying *slog.Logger.
func (u *UI) Logger() *slog.Logger { return u.logger }

// IsTTY reports whether interactive inline spinner rendering is active.
func (u *UI) IsTTY() bool { return u.tty }

// SetTTY overrides TTY detection (useful for deterministic unit tests).
func (u *UI) SetTTY(tty bool) { u.tty = tty }

// Info logs a structured INFO message.
func (u *UI) Info(msg string, attrs ...slog.Attr) {
	u.logger.LogAttrs(context.Background(), slog.LevelInfo, msg, attrs...)
}

// Warn logs a structured WARN message.
func (u *UI) Warn(msg string, attrs ...slog.Attr) {
	u.logger.LogAttrs(context.Background(), slog.LevelWarn, msg, attrs...)
}

// Error logs a structured ERROR message.
func (u *UI) Error(msg string, attrs ...slog.Attr) {
	u.logger.LogAttrs(context.Background(), slog.LevelError, msg, attrs...)
}

// ParseLevel parses a log level string ("debug", "info", "warn", "error").
func ParseLevel(s string) slog.Level {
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

// IsTTY reports whether w is an os.File attached to a character device.
func IsTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && (fi.Mode()&os.ModeCharDevice) != 0
}

// UseColor resolves "always"|"never"|"auto" (respecting NO_COLOR and TERM=dumb).
func UseColor(mode string, w io.Writer) bool {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "always", "true", "on":
		return true
	case "never", "false", "off":
		return false
	default:
		if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
			return false
		}
		return IsTTY(w)
	}
}

// Paint wraps s in ANSI escape code when colorOn is true.
func Paint(colorOn bool, code, s string) string {
	if !colorOn {
		return s
	}
	return code + s + ANSIReset
}

// SpinOptions configures live task progress rendering.
type SpinOptions struct {
	Tick    time.Duration // Non-TTY heartbeat cadence (0 disables spinner & heartbeats)
	Timeout time.Duration // Optional timeout badge (e.g. "/60s")
	Logger  *slog.Logger  // Optional logger override for non-TTY heartbeats
}

// Spin executes fn while rendering a 30fps Braille spinner on TTYs (or periodic heartbeats in CI).
func Spin[T any](u *UI, task string, opts SpinOptions, fn func() (T, error)) (T, error) {
	if u == nil || opts.Tick <= 0 {
		return fn()
	}

	type res struct {
		val T
		err error
	}
	done := make(chan res, 1)
	start := time.Now()
	go func() {
		v, err := fn()
		done <- res{val: v, err: err}
	}()

	interval := opts.Tick
	if u.tty && interval > 33*time.Millisecond {
		interval = 33 * time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log := opts.Logger
	if log == nil {
		log = u.logger
	}

	spinIdx := 0
	drewInline := false
	limitNote := ""
	if opts.Timeout > 0 {
		limitNote = fmt.Sprintf("/%s", opts.Timeout)
	}

	for {
		select {
		case got := <-done:
			if drewInline {
				u.mu.Lock()
				_, _ = io.WriteString(u.w, ANSIClearLine)
				u.mu.Unlock()
			}
			return got.val, got.err

		case <-ticker.C:
			if u.tty {
				frame := brailleFrames[spinIdx%len(brailleFrames)]
				spinIdx++
				el := time.Since(start).Seconds()
				dots := strings.Repeat(".", int(el*2)%3+1)
				u.mu.Lock()
				_, _ = fmt.Fprintf(u.w, "%s%s%s %5.1fs%s%s %s%s",
					ANSIClearLine, ANSICyan, frame, el, limitNote, ANSIReset, task, dots)
				u.mu.Unlock()
				drewInline = true
			} else {
				secs := max(int(time.Since(start).Round(time.Second).Seconds()), 1)
				log.Info(fmt.Sprintf("running %ds", secs), slog.String("task", task))
			}
		}
	}
}

type consoleHandler struct {
	ui    *UI
	level slog.Level
	attrs []slog.Attr
	group string
}

func (h *consoleHandler) Enabled(_ context.Context, lvl slog.Level) bool {
	return lvl >= h.level
}

func (h *consoleHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	cp := *h
	scoped := make([]slog.Attr, 0, len(h.attrs)+len(attrs))
	scoped = append(scoped, h.attrs...)
	for _, a := range attrs {
		a.Value = a.Value.Resolve()
		if a.Equal(slog.Attr{}) {
			continue
		}
		if h.group != "" {
			a.Key = h.group + "." + a.Key
		}
		scoped = append(scoped, a)
	}
	cp.attrs = scoped
	return &cp
}

func (h *consoleHandler) WithGroup(name string) slog.Handler {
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

func (h *consoleHandler) Handle(_ context.Context, r slog.Record) error {
	var b bytes.Buffer
	lvlLabel, lvlColor := "INFO ", ANSICyan
	switch {
	case r.Level < slog.LevelInfo:
		lvlLabel, lvlColor = "DEBUG", ANSIDim
	case r.Level >= slog.LevelError:
		lvlLabel, lvlColor = "ERROR", ANSIRed+ANSIBold
	case r.Level >= slog.LevelWarn:
		lvlLabel, lvlColor = "WARN ", ANSIYellow+ANSIBold
	}

	if h.ui.color {
		fmt.Fprintf(&b, "%s%s%s %s", lvlColor, lvlLabel, ANSIReset, r.Message)
	} else {
		fmt.Fprintf(&b, "%s %s", lvlLabel, r.Message)
	}

	writeKV := func(k string, val slog.Value) {
		v := formatAttrVal(val)
		if h.ui.color {
			fmt.Fprintf(&b, " %s%s=%s%s", ANSIDim, k, ANSIReset, v)
		} else {
			fmt.Fprintf(&b, " %s=%s", k, v)
		}
	}
	for _, a := range h.attrs {
		writeKV(a.Key, a.Value)
	}
	r.Attrs(func(a slog.Attr) bool {
		a.Value = a.Value.Resolve()
		if a.Equal(slog.Attr{}) {
			return true
		}
		k := a.Key
		if h.group != "" {
			k = h.group + "." + k
		}
		writeKV(k, a.Value)
		return true
	})
	b.WriteByte('\n')

	h.ui.mu.Lock()
	defer h.ui.mu.Unlock()
	_, err := h.ui.w.Write(b.Bytes())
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
