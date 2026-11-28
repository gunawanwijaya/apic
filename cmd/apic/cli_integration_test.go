package main_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func buildAPICBinary(t *testing.T) string {
	t.Helper()
	binName := "apic"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(t.TempDir(), binName)
	cmd := exec.Command("go", "build", "-o", binPath, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build apic binary: %v\n%s", err, out)
	}
	return binPath
}

func runBin(bin string, args ...string) (stdout, stderr string, exitCode int) {
	cmd := exec.Command(bin, args...)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}
	return outBuf.String(), errBuf.String(), exitCode
}

func TestCLIBinaryContract(t *testing.T) {
	bin := buildAPICBinary(t)

	t.Run("UsageAndExitCode2", func(t *testing.T) {
		for _, args := range [][]string{{}, {"unknown-cmd"}} {
			stdout, stderr, code := runBin(bin, args...)
			if code != 2 {
				t.Fatalf("args=%v: exit=%d, want 2 (stderr=%q)", args, code, stderr)
			}
			if stdout != "" {
				t.Fatalf("args=%v: expected empty stdout, got %q", args, stdout)
			}
			if !strings.Contains(stderr, "Usage:") {
				t.Fatalf("args=%v: expected Usage on stderr, got %q", args, stderr)
			}
		}
	})

	t.Run("VersionFlags", func(t *testing.T) {
		for _, arg := range []string{"version", "-v", "--version"} {
			stdout, stderr, code := runBin(bin, arg)
			if code != 0 || stderr != "" || !strings.HasPrefix(stdout, "apic ") {
				t.Fatalf("%s: code=%d stdout=%q stderr=%q", arg, code, stdout, stderr)
			}
		}
	})

	t.Run("UpgradeGenCompilesAndDeterministic", func(t *testing.T) {
		tmp := t.TempDir()
		inPath := filepath.Join(tmp, "swagger.json")
		upPath := filepath.Join(tmp, "openapi.json")
		upPath2 := filepath.Join(tmp, "openapi2.json")
		modDir := filepath.Join(tmp, "sdkmod")
		_ = os.MkdirAll(modDir, 0o755)
		_ = os.WriteFile(filepath.Join(modDir, "go.mod"), []byte("module example.com/clisdk\n\ngo 1.26\n"), 0o644)

		swag := `{
			"swagger": "2.0",
			"info": { "title": "CLI Store", "version": "1.0.0" },
			"host": "store.example.com",
			"basePath": "/v1",
			"schemes": ["https"],
			"definitions": {
				"Order": {
					"type": "object",
					"required": ["id"],
					"properties": {
						"id": { "type": "string", "format": "uuid" },
						"ship_date": { "type": "string", "format": "date" },
						"retries": { "type": "integer", "default": 2 }
					}
				}
			},
			"paths": {
				"/orders/{id}": {
					"get": {
						"operationId": "getOrder",
						"parameters": [
							{ "name": "id", "in": "path", "required": true, "type": "string" }
						],
						"responses": {
							"200": { "description": "ok", "schema": { "$ref": "#/definitions/Order" } }
						}
					}
				}
			}
		}`
		_ = os.WriteFile(inPath, []byte(swag), 0o644)

		// Upgrade twice and verify idempotency
		stdout, stderr, code := runBin(bin, "upgrade", "-in", inPath, "-out", upPath)
		if code != 0 || stderr != "" || !strings.Contains(stdout, "OpenAPI 3.2.1") {
			t.Fatalf("upgrade #1 failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		_, stderr, code = runBin(bin, "upgrade", "-in", upPath, "-out", upPath2)
		if code != 0 || stderr != "" {
			t.Fatalf("upgrade #2 failed: code=%d stderr=%q", code, stderr)
		}
		b1, _ := os.ReadFile(upPath)
		b2, _ := os.ReadFile(upPath2)
		if !bytes.Equal(b1, b2) {
			t.Fatalf("upgrade not idempotent across CLI invocations")
		}

		// Generate full SDK twice and verify byte-identical output + clean go vet/build
		gen1 := filepath.Join(modDir, "sdk_gen.go")
		gen2 := filepath.Join(tmp, "sdk_gen_copy.go")
		stdout, stderr, code = runBin(bin, "gen", "-in", upPath, "-out", gen1, "-pkg", "clisdk")
		if code != 0 || stderr != "" || !strings.Contains(stdout, "generated ") {
			t.Fatalf("gen #1 failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		_, stderr, code = runBin(bin, "gen", "-in", upPath, "-out", gen2, "-pkg", "clisdk")
		if code != 0 || stderr != "" {
			t.Fatalf("gen #2 failed: code=%d stderr=%q", code, stderr)
		}
		g1, _ := os.ReadFile(gen1)
		g2, _ := os.ReadFile(gen2)
		if !bytes.Equal(g1, g2) {
			t.Fatalf("gen output not deterministic across CLI invocations")
		}

		// Contract-only subpackage in same module
		contractFile := filepath.Join(modDir, "contract", "contract_gen.go")
		_, stderr, code = runBin(bin, "gen", "-in", upPath, "-out", contractFile, "-pkg", "contract", "-components", "none")
		if code != 0 || stderr != "" {
			t.Fatalf("gen contract failed: code=%d stderr=%q", code, stderr)
		}

		vetCmd := exec.Command("go", "vet", "./...")
		vetCmd.Dir = modDir
		if out, err := vetCmd.CombinedOutput(); err != nil {
			t.Fatalf("go vet on CLI-generated SDK failed: %v\n%s", err, out)
		}
		buildCmd := exec.Command("go", "build", "./...")
		buildCmd.Dir = modDir
		if out, err := buildCmd.CombinedOutput(); err != nil {
			t.Fatalf("go build on CLI-generated SDK failed: %v\n%s", err, out)
		}
	})

	t.Run("DiffExitCodesAndStreams", func(t *testing.T) {
		tmp := t.TempDir()
		v1 := filepath.Join(tmp, "v1.json")
		v2Additive := filepath.Join(tmp, "v2_add.json")
		v2Breaking := filepath.Join(tmp, "v2_brk.json")

		_ = os.WriteFile(v1, []byte(`{"openapi":"3.2.1","info":{"title":"API","version":"1.0"},"paths":{"/a":{"get":{"operationId":"getA","responses":{"200":{}}}}}}`), 0o644)
		_ = os.WriteFile(v2Additive, []byte(`{"openapi":"3.2.1","info":{"title":"API","version":"1.1"},"paths":{"/a":{"get":{"operationId":"getA","responses":{"200":{}}}},"/b":{"get":{"operationId":"getB","responses":{"200":{}}}}}}`), 0o644)
		_ = os.WriteFile(v2Breaking, []byte(`{"openapi":"3.2.1","info":{"title":"API","version":"2.0"},"paths":{"/b":{"get":{"operationId":"getB","responses":{"200":{}}}}}}`), 0o644)

		// Non-breaking with -fail-on-breaking exits 0
		stdout, stderr, code := runBin(bin, "diff", "-fail-on-breaking", v1, v2Additive)
		if code != 0 || stderr != "" || !strings.Contains(stdout, "GET /b") {
			t.Fatalf("additive diff: code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}

		// Breaking with -json -fail-on-breaking exits 1, writes valid JSON to stdout AND error to stderr
		stdout, stderr, code = runBin(bin, "diff", "-json", "-fail-on-breaking", v1, v2Breaking)
		if code != 1 {
			t.Fatalf("breaking diff exit=%d, want 1", code)
		}
		if !strings.Contains(stderr, "breaking change") {
			t.Fatalf("expected breaking error on stderr, got %q", stderr)
		}
		var rep openapi.DiffReport
		if err := json.Unmarshal([]byte(stdout), &rep); err != nil {
			t.Fatalf("expected valid JSON report on stdout: %v\n%s", err, stdout)
		}
		if !rep.HasBreaking() {
			t.Fatalf("expected HasBreaking()=true, got %+v", rep)
		}
	})

	t.Run("ErrorHandlingNoPanics", func(t *testing.T) {
		tmp := t.TempDir()
		badJSON := filepath.Join(tmp, "bad.json")
		_ = os.WriteFile(badJSON, []byte(`{"openapi":`), 0o644)
		outGo := filepath.Join(tmp, "out.go")

		cases := [][]string{
			{"gen", "-in", filepath.Join(tmp, "does-not-exist.json"), "-out", outGo},
			{"gen", "-in", badJSON, "-out", outGo},
			{"gen", "-in", badJSON, "-out", outGo, "-components", "none,client"},
			{"upgrade", "-in", badJSON, "-out", filepath.Join(tmp, "u.json")},
			{"diff", badJSON},
			{"spec", "-format", "nope"},
		}
		for _, args := range cases {
			stdout, stderr, code := runBin(bin, args...)
			if code != 1 {
				t.Fatalf("args=%v: exit=%d, want 1", args, code)
			}
			if stdout != "" {
				t.Fatalf("args=%v: expected empty stdout on error, got %q", args, stdout)
			}
			if stderr == "" || strings.Contains(stderr, "panic:") {
				t.Fatalf("args=%v: unexpected stderr %q", args, stderr)
			}
		}
	})
}
