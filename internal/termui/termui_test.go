package termui_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gunawanwijaya/apic/internal/termui"
)

func TestTermUILoggingColorsGroupsJSONAndSpin(t *testing.T) {
	var buf bytes.Buffer
	ui := termui.New(termui.Options{
		Writer:    &buf,
		Level:     "debug",
		ColorMode: "never",
		Format:    "text",
	})
	ui.Logger().Debug("dbg", slog.Float64("pct", 89.456))
	ui.Info("compiled", slog.String("out", "openapi.json"), slog.String("msg", "hello world"))
	ui.Warn("careful", slog.String("empty", ""))
	ui.Error("boom", slog.Attr{})

	sub := ui.Logger().With(slog.String("tool", "hew")).WithGroup("").WithGroup("net").WithGroup("http")
	sub.Info("fetched", slog.Int("status", 200))

	got := buf.String()
	for _, want := range []string{
		"DEBUG dbg pct=89.46",
		`INFO  compiled out=openapi.json msg="hello world"`,
		`WARN  careful empty=""`,
		"ERROR boom",
		"INFO  fetched tool=hew net.http.status=200",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}

	// Color="always" mode + Paint
	var cbuf bytes.Buffer
	cui := termui.New(termui.Options{Writer: &cbuf, Level: "info", ColorMode: "always"})
	cui.Info("colored", slog.String("k", "v"))
	if !strings.Contains(cbuf.String(), termui.ANSICyan) {
		t.Fatalf("expected ANSI color in output: %q", cbuf.String())
	}
	if termui.Paint(false, termui.ANSIRed, "x") != "x" || !strings.Contains(termui.Paint(true, termui.ANSIRed, "x"), "x") {
		t.Fatal("Paint mismatch")
	}

	// JSON format + level filtering
	var jbuf bytes.Buffer
	jui := termui.New(termui.Options{Writer: &jbuf, Level: "warn", Format: "json"})
	jui.Info("ignored")
	jui.Error("json-err", slog.String("k", "v"))
	if strings.Contains(jbuf.String(), "ignored") || !json.Valid(jbuf.Bytes()) {
		t.Fatalf("unexpected JSON output: %s", jbuf.String())
	}
	_ = termui.ParseLevel("error")

	// Spin in non-TTY heartbeat mode
	buf.Reset()
	v, err := termui.Spin(ui, "pulling spec", termui.SpinOptions{
		Tick:    15 * time.Millisecond,
		Timeout: 5 * time.Second,
	}, func() (int, error) {
		time.Sleep(40 * time.Millisecond)
		return 42, nil
	})
	if err != nil || v != 42 || !strings.Contains(buf.String(), `task="pulling spec"`) {
		t.Fatalf("non-TTY Spin mismatch: v=%d err=%v out=%q", v, err, buf.String())
	}

	// Spin in simulated TTY inline spinner mode
	var ttyBuf bytes.Buffer
	ttyUI := termui.New(termui.Options{Writer: &ttyBuf, ColorMode: "always"})
	ttyUI.SetTTY(true)
	_, _ = termui.Spin(ttyUI, "tty task", termui.SpinOptions{
		Tick:    500 * time.Millisecond,
		Timeout: 10 * time.Second,
	}, func() (int, error) {
		time.Sleep(55 * time.Millisecond)
		return 1, nil
	})
	if !strings.Contains(ttyBuf.String(), "tty task.") || !strings.HasSuffix(ttyBuf.String(), termui.ANSIClearLine) {
		t.Fatalf("expected TTY spinner frames + final clear line, got %q", ttyBuf.String())
	}

	// Fast-path Spin (Tick=0 / nil UI) + env checks
	if res, _ := termui.Spin(nil, "noop", termui.SpinOptions{}, func() (string, error) { return "ok", nil }); res != "ok" {
		t.Fatal("nil Spin failed")
	}
	t.Setenv("NO_COLOR", "1")
	if termui.UseColor("auto", os.Stderr) || termui.IsTTY(&buf) {
		t.Fatal("expected NO_COLOR / buffer to disable color & TTY")
	}
}
