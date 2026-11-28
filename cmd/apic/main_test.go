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
	rawSpec, _ := os.ReadFile(specPath)
	if !strings.Contains(string(rawSpec), `"openapi": "3.2.1"`) {
		t.Fatalf("expected OpenAPI 3.2.1 output by default, got:\n%s", string(rawSpec))
	}

	spec31Path := filepath.Join(t.TempDir(), "openapi31.json")
	if err := runSpec([]string{"-format", "telegram/bot", "-in", dir, "-out", spec31Path, "-target", "3.1"}); err != nil {
		t.Fatalf("runSpec -target 3.1: %v", err)
	}
	rawSpec31, _ := os.ReadFile(spec31Path)
	if !strings.Contains(string(rawSpec31), `"openapi": "3.1.1"`) {
		t.Fatalf("expected OpenAPI 3.1.1 output with -target 3.1, got:\n%s", string(rawSpec31))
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

func TestCLIUpgradeAndLegacySwagger2GenAndDiff(t *testing.T) {
	tmp := t.TempDir()
	swag2Path := filepath.Join(tmp, "swagger.json")
	upgradedPath := filepath.Join(tmp, "openapi.json")
	genPath := filepath.Join(tmp, "pet_gen.go")

	swag2 := `{
		"swagger": "2.0",
		"info": { "title": "Pet API", "version": "1.0.0" },
		"host": "pets.example.com",
		"basePath": "/v1",
		"schemes": ["https"],
		"produces": ["application/json"],
		"definitions": {
			"Pet": {
				"type": "object",
				"required": ["id"],
				"properties": {
					"id": { "type": "integer", "format": "int64" },
					"nick": { "type": "string", "x-nullable": true }
				}
			}
		},
		"paths": {
			"/pets/{id}": {
				"get": {
					"operationId": "getPet",
					"parameters": [
						{ "name": "id", "in": "path", "required": true, "type": "integer", "format": "int64" }
					],
					"responses": {
						"200": { "description": "OK", "schema": { "$ref": "#/definitions/Pet" } }
					}
				}
			}
		}
	}`
	_ = os.WriteFile(swag2Path, []byte(swag2), 0o644)

	// 1. Direct `apic gen` on Swagger 2.0 auto-upgrades in memory
	if err := runGen([]string{"-in", swag2Path, "-out", genPath, "-pkg", "pet"}); err != nil {
		t.Fatalf("runGen directly on Swagger 2.0 failed: %v", err)
	}

	// 2. `apic upgrade` writes OpenAPI 3.2.1 to disk
	if err := runUpgrade([]string{"-in", swag2Path, "-out", upgradedPath}); err != nil {
		t.Fatalf("runUpgrade failed: %v", err)
	}

	// 3. `apic diff` between Swagger 2.0 and upgraded OpenAPI 3.2.1 has zero semantic changes
	var diffOut bytes.Buffer
	if err := runDiff([]string{"-fail-on-breaking", swag2Path, upgradedPath}, &diffOut); err != nil {
		t.Fatalf("expected zero diff between Swagger 2.0 and upgraded 3.2.1, got err=%v:\n%s", err, diffOut.String())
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
		"openapi": "3.2.1",
		"info": { "title": "Demo", "version": "2.0.0" },
		"paths": {
			"/ping": { "get": { "operationId": "ping", "responses": { "200": {} } } },
			"/extra": { "query": { "operationId": "queryExtra", "responses": { "200": {} } } }
		}
	}`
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
