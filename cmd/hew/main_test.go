package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestHewPullOfflinePipeYAMLCheckAndSnapshot(t *testing.T) {
	tmp := t.TempDir()

	// 1. Offline pull from canonical api@10.5.md to stdout ('-') -> pure JSON on stdout, trace on stderr
	var stdout, stderr bytes.Buffer
	if code := run([]string{"pull", "telegram/bot", "-snapshot=10.5", "-out", "-"}, &stdout, &stderr); code != 0 {
		t.Fatalf("hew pull -snapshot=10.5 -out - failed: code=%d stderr=%s", code, stderr.String())
	}
	if !json.Valid(stdout.Bytes()) || !strings.Contains(stdout.String(), `"openapi": "3.2.1"`) {
		t.Fatalf("expected valid OpenAPI 3.2.1 JSON on stdout, got:\n%s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "version=10.5") {
		t.Fatalf("expected structured version=10.5 log on stderr, got %q", stderr.String())
	}

	// Verify full 426-schema canonical snapshot compiles cleanly with golang.Generate!
	doc, err := openapi.ParseAndUpgrade(stdout.Bytes(), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade hewed spec: %v", err)
	}
	if _, err := golang.Generate(doc, golang.Options{Package: "tg"}); err != nil {
		t.Fatalf("golang.Generate from hewed spec: %v", err)
	}

	// 2. Offline pull to .yaml file
	yamlPath := filepath.Join(tmp, "out", "tg.yaml")
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"pull", "telegram/bot", "-offline", "-out", yamlPath}, &stdout, &stderr); code != 0 {
		t.Fatalf("hew pull .yaml failed: code=%d stderr=%s", code, stderr.String())
	}
	rawYAML, err := os.ReadFile(yamlPath)
	if err != nil || !bytes.Contains(rawYAML, []byte("openapi: 3.2.1")) {
		t.Fatalf("expected YAML output, got err=%v", err)
	}

	// 3. Single-file monolithic Markdown -> hew snapshot -> pull -in api@9.9.md & check
	monoMD := filepath.Join(tmp, "api_raw.md")
	monoContent := "#### November 30, 2026\n##### Bot API 9.9\n\n" +
		"# User\n|Field|Type|Description|\n|-----------|\n|id|Integer|ID|\n\n" +
		"# getMe\nReturns [User](/bots/api/types/user.md).\n"
	_ = os.WriteFile(monoMD, []byte(monoContent), 0o600)

	snapFile := filepath.Join(tmp, "api@9.9.md")
	if code := run([]string{"snapshot", "telegram/bot", "-in", monoMD, "-out", snapFile}, &stdout, &stderr); code != 0 {
		t.Fatalf("hew snapshot single-file failed: code=%d stderr=%s", code, stderr.String())
	}

	outFromSnap := filepath.Join(tmp, "from_snap.json")
	if code := run([]string{"pull", "telegram/bot", "-in", snapFile, "-out", outFromSnap}, &stdout, &stderr); code != 0 {
		t.Fatalf("hew pull -in api@9.9.md failed: code=%d stderr=%s", code, stderr.String())
	}

	// Check subset monoMD against canonical 10.5 snapshot -> breaking!
	stdout.Reset()
	if code := run([]string{"check", "telegram/bot", "-snapshot=10.5", "-in", monoMD, "-json", "-fail-on-breaking"}, &stdout, &stderr); code != 1 {
		t.Fatalf("expected breaking drift exit 1, got %d", code)
	}
	if !json.Valid(stdout.Bytes()) {
		t.Fatalf("expected valid JSON diff report on stdout, got %q", stdout.String())
	}
	stdout.Reset()
	if code := run([]string{"check", "telegram/bot", "-in", monoMD}, &stdout, &stderr); code != 0 {
		t.Fatalf("expected advisory check exit 0, got %d", code)
	}

	// 4. list, version, help, error branches
	for _, okArgs := range [][]string{{"list"}, {"version"}, {"--help"}} {
		if code := run(okArgs, &stdout, &stderr); code != 0 {
			t.Fatalf("run(%v) = %d", okArgs, code)
		}
	}
	_ = formatVersion(&debug.BuildInfo{
		GoVersion: "go1.26.1",
		Main:      debug.Module{Version: "v0.5.0"},
		Settings:  []debug.BuildSetting{{Key: "vcs.revision", Value: "1234567890abcdef"}, {Key: "vcs.modified", Value: "true"}},
	}, true)

	if code := run(nil, &stdout, &stderr); code != 2 || run([]string{"bogus"}, &stdout, &stderr) != 2 {
		t.Fatal("expected exit 2 on missing/unknown subcommand")
	}
	for _, errArgs := range [][]string{
		{"pull"},
		{"pull", "unknown/api", "-offline"},
		{"pull", "telegram/bot", "-snapshot=99.99"},
		{"pull", "telegram/bot", "-offline", "-out", "bad.txt"},
		{"pull", "telegram/bot", "-badflag"},
		{"check"},
		{"snapshot", "unknown/api"},
	} {
		if code := run(errArgs, &stdout, &stderr); code != 1 {
			t.Fatalf("expected exit 1 for %v, got %d", errArgs, code)
		}
	}
}
