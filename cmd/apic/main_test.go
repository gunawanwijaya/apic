package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestCLIFormatsAndErrors(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "types"), 0o755)
	_ = os.MkdirAll(filepath.Join(dir, "methods"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "types", "user.md"), []byte("# User\n|Field|Type|Description|\n|-----------|\n|id|Integer|ID|\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "methods", "getme.md"), []byte("# getMe\nReturns [User](/bots/api/types/user.md).\n"), 0o644)

	specPath := filepath.Join(t.TempDir(), "openapi.json")
	if err := runSpec([]string{"-format", "telegram/bot", "-in", dir, "-out", specPath}); err != nil {
		t.Fatalf("runSpec: %v", err)
	}

	genPath := filepath.Join(t.TempDir(), "sdk_gen.go")
	if err := runGen([]string{"-in", specPath, "-out", genPath, "-pkg", "demo", "-components", "client,webhook", "-methods", "getMe"}); err != nil {
		t.Fatalf("runGen: %v", err)
	}
	if _, err := os.Stat(genPath); err != nil {
		t.Fatalf("expected generated file: %v", err)
	}

	if err := runGen([]string{"-in", specPath, "-out", genPath, "-components", "invalid"}); err == nil {
		t.Fatal("expected error for unknown component")
	}
	if err := runSpec([]string{"-format", "bad-format"}); err == nil {
		t.Fatal("expected error for unsupported format")
	}
}

func TestCLIDiff(t *testing.T) {
	tmp := t.TempDir()
	oldPath := filepath.Join(tmp, "old.json")
	newPath := filepath.Join(tmp, "new.json")

	oldSpec := `{
		"openapi": "3.1.0",
		"info": { "title": "Demo", "version": "1.0.0" },
		"paths": {
			"/ping": { "get": { "operationId": "ping", "responses": { "200": { "description": "OK" } } } },
			"/gone": { "delete": { "operationId": "removeGone", "responses": { "204": { "description": "No Content" } } } }
		}
	}`
	newSpec := `{
		"openapi": "3.1.0",
		"info": { "title": "Demo", "version": "2.0.0" },
		"paths": {
			"/ping": { "get": { "operationId": "ping", "responses": { "200": { "description": "OK" } } } },
			"/extra": { "post": { "operationId": "addExtra", "responses": { "201": { "description": "Created" } } } }
		}
	}`
	_ = os.WriteFile(oldPath, []byte(oldSpec), 0o644)
	_ = os.WriteFile(newPath, []byte(newSpec), 0o644)

	// Text diff succeeds without -fail-on-breaking
	var textOut bytes.Buffer
	if err := runDiff([]string{oldPath, newPath}, &textOut); err != nil {
		t.Fatalf("runDiff text: %v", err)
	}
	if !strings.Contains(textOut.String(), "DELETE /gone") || !strings.Contains(textOut.String(), "POST /extra") {
		t.Fatalf("unexpected text diff:\n%s", textOut.String())
	}

	// JSON diff with -fail-on-breaking writes valid JSON and returns breaking error
	var jsonOut bytes.Buffer
	err := runDiff([]string{"-json", "-fail-on-breaking", oldPath, newPath}, &jsonOut)
	if err == nil || !strings.Contains(err.Error(), "1 breaking change") {
		t.Fatalf("expected breaking error, got: %v", err)
	}
	var rep openapi.DiffReport
	if err := json.Unmarshal(jsonOut.Bytes(), &rep); err != nil {
		t.Fatalf("invalid JSON report: %v\n%s", err, jsonOut.String())
	}
	if rep.OldVersion != "1.0.0" || rep.NewVersion != "2.0.0" || rep.BreakingCount() != 1 {
		t.Fatalf("unexpected DiffReport: %+v", rep)
	}

	// Identical specs pass -fail-on-breaking
	var sameOut bytes.Buffer
	if err := runDiff([]string{"-fail-on-breaking", oldPath, oldPath}, &sameOut); err != nil {
		t.Fatalf("expected clean diff on identical specs, got: %v", err)
	}

	// Bad arity returns usage error
	if err := runDiff([]string{oldPath}, &sameOut); err == nil {
		t.Fatal("expected usage error when missing second file")
	}
}

func TestFormatVersion(t *testing.T) {
	info := &debug.BuildInfo{
		GoVersion: "go1.26.0",
		Main:      debug.Module{Version: "v0.3.0"},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "0123456789abcdef9999"},
			{Key: "vcs.modified", Value: "true"},
		},
	}
	got := formatVersion(info, true)
	want := "apic v0.3.0 (0123456789ab-dirty, go1.26.0)"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	if fallback := formatVersion(nil, false); !strings.HasPrefix(fallback, "apic dev (") {
		t.Fatalf("unexpected fallback version: %q", fallback)
	}
}
