package main

import (
	"bytes"
	"encoding/json"
	"io"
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
	if err := runSpec([]string{"-format", "telegram/bot", "-in", dir, "-out", specPath}, io.Discard); err != nil {
		t.Fatalf("runSpec: %v", err)
	}
	rawSpec, _ := os.ReadFile(specPath)
	if !strings.Contains(string(rawSpec), `"openapi": "3.2.1"`) {
		t.Fatalf("expected OpenAPI 3.2.1 output by default, got:\n%s", string(rawSpec))
	}

	spec31Path := filepath.Join(t.TempDir(), "openapi31.json")
	if err := runSpec([]string{"-format", "telegram/bot", "-in", dir, "-out", spec31Path, "-target", "3.1"}, io.Discard); err != nil {
		t.Fatalf("runSpec -target 3.1: %v", err)
	}
	rawSpec31, _ := os.ReadFile(spec31Path)
	if !strings.Contains(string(rawSpec31), `"openapi": "3.1.1"`) {
		t.Fatalf("expected OpenAPI 3.1.1 output with -target 3.1, got:\n%s", string(rawSpec31))
	}

	genPath := filepath.Join(t.TempDir(), "sdk_gen.go")
	if err := runGen([]string{"-in", specPath, "-out", genPath, "-pkg", "demo", "-components", "client,webhook", "-methods", "getMe"}, io.Discard); err != nil {
		t.Fatalf("runGen: %v", err)
	}
	if _, err := os.Stat(genPath); err != nil {
		t.Fatalf("expected generated file: %v", err)
	}

	if err := runGen([]string{"-in", specPath, "-out", genPath, "-components", "invalid"}, io.Discard); err == nil {
		t.Fatal("expected error for unknown component")
	}
	if err := runGen([]string{"-in", specPath, "-out", genPath, "-components", "none,client"}, io.Discard); err == nil {
		t.Fatal("expected error combining none with client")
	}
	if err := runGen([]string{"-in", specPath, "-out", genPath, "-components", "none"}, io.Discard); err != nil {
		t.Fatalf("runGen -components none: %v", err)
	}
	if err := runSpec([]string{"-format", "bad-format"}, io.Discard); err == nil {
		t.Fatal("expected error for unsupported format")
	}
}

func TestCLIUpgradeAndLegacySwagger2GenAndDiff(t *testing.T) {
	tmp := t.TempDir()
	swag2Path := filepath.Join(tmp, "swagger.json")
	upgradedPath := filepath.Join(tmp, "openapi.json")
	genPath := filepath.Join(tmp, "pet_gen.go")

	swag2 := "{\n" +
		"  \"swagger\": \"2.0\",\n" +
		"  \"info\": { \"title\": \"Pet API\", \"version\": \"1.0.0\" },\n" +
		"  \"host\": \"pets.example.com\",\n" +
		"  \"basePath\": \"/v1\",\n" +
		"  \"schemes\": [\"https\"],\n" +
		"  \"produces\": [\"application/json\"],\n" +
		"  \"definitions\": {\n" +
		"    \"Pet\": {\n" +
		"      \"type\": \"object\",\n" +
		"      \"required\": [\"id\"],\n" +
		"      \"properties\": {\n" +
		"        \"id\": { \"type\": \"integer\", \"format\": \"int64\" },\n" +
		"        \"nick\": { \"type\": \"string\", \"x-nullable\": true }\n" +
		"      }\n" +
		"    }\n" +
		"  },\n" +
		"  \"paths\": {\n" +
		"    \"/pets/{id}\": {\n" +
		"      \"get\": {\n" +
		"        \"operationId\": \"getPet\",\n" +
		"        \"parameters\": [\n" +
		"          { \"name\": \"id\", \"in\": \"path\", \"required\": true, \"type\": \"integer\", \"format\": \"int64\" }\n" +
		"        ],\n" +
		"        \"responses\": {\n" +
		"          \"200\": { \"description\": \"OK\", \"schema\": { \"\x24ref\": \"#/definitions/Pet\" } }\n" +
		"        }\n" +
		"      }\n" +
		"    }\n" +
		"  }\n" +
		"}"
	_ = os.WriteFile(swag2Path, []byte(swag2), 0o644)

	if err := runGen([]string{"-in", swag2Path, "-out", genPath, "-pkg", "pet"}, io.Discard); err != nil {
		t.Fatalf("runGen directly on Swagger 2.0 failed: %v", err)
	}
	if err := runUpgrade([]string{"-in", swag2Path, "-out", upgradedPath}, io.Discard); err != nil {
		t.Fatalf("runUpgrade failed: %v", err)
	}

	var diffOut bytes.Buffer
	if err := runDiff([]string{"-fail-on-breaking", swag2Path, upgradedPath}, &diffOut); err != nil {
		t.Fatalf("expected zero diff between Swagger 2.0 and upgraded 3.2.1, got err=%v:\n%s", err, diffOut.String())
	}
}

func TestCLIDiff(t *testing.T) {
	tmp := t.TempDir()
	oldPath := filepath.Join(tmp, "old.json")
	newPath := filepath.Join(tmp, "new.json")

	oldSpec := `{"openapi":"3.1.0","info":{"title":"Demo","version":"1.0.0"},"paths":{"/ping":{"get":{"operationId":"ping","responses":{"200":{"description":"OK"}}}},"\/gone":{"delete":{"operationId":"removeGone","responses":{"204":{"description":"No Content"}}}}}}`
	oldSpec = strings.ReplaceAll(oldSpec, `\/`, `/`)
	newSpec := `{"openapi":"3.2.1","info":{"title":"Demo","version":"2.0.0"},"paths":{"/ping":{"get":{"operationId":"ping","responses":{"200":{}}}},"/extra":{"query":{"operationId":"queryExtra","responses":{"200":{}}}}}}`
	_ = os.WriteFile(oldPath, []byte(oldSpec), 0o644)
	_ = os.WriteFile(newPath, []byte(newSpec), 0o644)

	var textOut bytes.Buffer
	if err := runDiff([]string{oldPath, newPath}, &textOut); err != nil {
		t.Fatalf("runDiff text: %v", err)
	}
	if !strings.Contains(textOut.String(), "DELETE /gone") || !strings.Contains(textOut.String(), "QUERY /extra") {
		t.Fatalf("unexpected text diff:\n%s", textOut.String())
	}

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

	var sameOut bytes.Buffer
	if err := runDiff([]string{"-fail-on-breaking", oldPath, oldPath}, &sameOut); err != nil {
		t.Fatalf("expected clean diff on identical specs, got: %v", err)
	}
	if err := runDiff([]string{oldPath}, &sameOut); err == nil {
		t.Fatal("expected usage error when missing second file")
	}
}

func TestRunDispatchAndErrorPaths(t *testing.T) {
	tmp := t.TempDir()
	specPath := filepath.Join(tmp, "spec.json")
	upPath := filepath.Join(tmp, "up.json")
	genPath := filepath.Join(tmp, "out", "sdk_gen.go")
	badPath := filepath.Join(tmp, "bad.json")
	missingPath := filepath.Join(tmp, "missing.json")
	_ = os.WriteFile(specPath, []byte(`{"openapi":"3.1.0","info":{"title":"Mini","version":"1.0"},"paths":{"/ping":{"get":{"operationId":"ping","responses":{"200":{}}}}}}`), 0o644)
	_ = os.WriteFile(badPath, []byte(`{not-json`), 0o644)

	shards := filepath.Join(tmp, "shards")
	_ = os.MkdirAll(filepath.Join(shards, "types"), 0o755)
	_ = os.MkdirAll(filepath.Join(shards, "methods"), 0o755)
	_ = os.WriteFile(filepath.Join(shards, "types", "user.md"), []byte("# User\n|Field|Type|Description|\n|-----------|\n|id|Integer|ID|\n"), 0o644)
	_ = os.WriteFile(filepath.Join(shards, "methods", "getme.md"), []byte("# getMe\nReturns [User](/bots/api/types/user.md).\n"), 0o644)

	cases := []struct {
		name     string
		args     []string
		wantCode int
	}{
		{"no-args", nil, 2},
		{"unknown-cmd", []string{"bogus"}, 2},
		{"version", []string{"version"}, 0},
		{"-v", []string{"-v"}, 0},
		{"spec-ok", []string{"spec", "-format", "telegram/bot", "-in", shards, "-out", filepath.Join(tmp, "tg", "openapi.json")}, 0},
		{"spec-bad-flag", []string{"spec", "-nope"}, 1},
		{"spec-bad-target", []string{"spec", "-format", "telegram/bot", "-in", shards, "-out", upPath, "-target", "9.9"}, 1},
		{"upgrade-ok", []string{"upgrade", "-in", specPath, "-out", upPath}, 0},
		{"upgrade-missing", []string{"upgrade", "-in", missingPath, "-out", upPath}, 1},
		{"upgrade-bad-json", []string{"upgrade", "-in", badPath, "-out", upPath}, 1},
		{"upgrade-bad-flag", []string{"upgrade", "-nope"}, 1},
		{"gen-ok", []string{"gen", "-in", specPath, "-out", genPath, "-pkg", "mini"}, 0},
		{"gen-missing", []string{"gen", "-in", missingPath, "-out", genPath}, 1},
		{"gen-bad-json", []string{"gen", "-in", badPath, "-out", genPath}, 1},
		{"gen-bad-flag", []string{"gen", "-nope"}, 1},
		{"diff-ok", []string{"diff", specPath, upPath}, 0},
		{"diff-bad-flag", []string{"diff", "-nope"}, 1},
		{"diff-missing-old", []string{"diff", missingPath, specPath}, 1},
		{"diff-missing-new", []string{"diff", specPath, missingPath}, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			got := run(tc.args, &stdout, &stderr)
			if got != tc.wantCode {
				t.Fatalf("run(%v) = %d, want %d (stdout=%q stderr=%q)", tc.args, got, tc.wantCode, stdout.String(), stderr.String())
			}
		})
	}
}

func TestFormatVersion(t *testing.T) {
	info := &debug.BuildInfo{
		GoVersion: "go1.26.0",
		Main:      debug.Module{Version: "v0.4.0"},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "0123456789abcdef9999"},
			{Key: "vcs.modified", Value: "true"},
		},
	}
	got := formatVersion(info, true)
	want := "apic v0.4.0 (0123456789ab-dirty, go1.26.0)"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	if fallback := formatVersion(nil, false); !strings.HasPrefix(fallback, "apic dev (") {
		t.Fatalf("unexpected fallback version: %q", fallback)
	}
}
