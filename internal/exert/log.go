package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"strings"
	"time"

	"github.com/gunawanwijaya/apic/internal/termui"
)

const (
	ansiReset  = termui.ANSIReset
	ansiDim    = termui.ANSIDim
	ansiRed    = termui.ANSIRed
	ansiGreen  = termui.ANSIGreen
	ansiYellow = termui.ANSIYellow
	ansiCyan   = termui.ANSICyan
	ansiBold   = termui.ANSIBold
)

type cmdRunner interface {
	LookPath(file string) (string, error)
	Run(ctx context.Context, dir string, name string, args ...string) (stdout, stderr []byte, err error)
}

type osRunner struct{}

func (osRunner) LookPath(file string) (string, error) {
	return exec.LookPath(file)
}

func (osRunner) Run(ctx context.Context, dir string, name string, args ...string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.WaitDelay = 500 * time.Millisecond
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	return outBuf.Bytes(), errBuf.Bytes(), err
}

func newLogger(levelStr, colorMode, outMode string, w io.Writer) *slog.Logger {
	return termui.New(termui.Options{
		Writer:    w,
		Level:     levelStr,
		ColorMode: colorMode,
		Format:    outMode,
	}).Logger()
}

func isTTY(w io.Writer) bool {
	return termui.IsTTY(w)
}

func useColor(mode string, w io.Writer) bool {
	return termui.UseColor(mode, w)
}

func paint(colorOn bool, code, s string) string {
	return termui.Paint(colorOn, code, s)
}

func (e *env) execTask(log *slog.Logger, dir, task string, tick, timeout time.Duration, name string, args ...string) ([]byte, []byte, error) {
	ctx := context.Background()
	var cancel context.CancelFunc
	if timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	start := time.Now()
	fullCmd := strings.TrimSpace(name + " " + strings.Join(args, " "))
	log.Info("starting "+task, slog.String("cmd", fullCmd))

	ui := termui.New(termui.Options{Writer: e.stderr, ColorMode: "auto"})
	ui.SetTTY(e.ttyErr)

	type cmdOut struct {
		out, errOut []byte
	}
	got, runErr := termui.Spin(ui, task, termui.SpinOptions{
		Tick:    tick,
		Timeout: timeout,
		Logger:  log,
	}, func() (cmdOut, error) {
		o, eOut, err := e.runner.Run(ctx, dir, name, args...)
		return cmdOut{out: o, errOut: eOut}, err
	})

	elapsed := time.Since(start).Round(10 * time.Millisecond)
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		tErr := fmt.Errorf("exceeded timeout (%s)", timeout)
		log.Error(task+" timed out", slog.String("elapsed", elapsed.String()), slog.String("limit", timeout.String()))
		return got.out, got.errOut, tErr
	}
	if runErr != nil {
		log.Error(task+" failed", slog.String("elapsed", elapsed.String()), slog.Any("err", runErr))
	} else {
		log.Info(task+" finished", slog.String("elapsed", elapsed.String()))
	}
	return got.out, got.errOut, runErr
}
