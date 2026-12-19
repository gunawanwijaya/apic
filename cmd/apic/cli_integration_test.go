//go:build !wasm

package main_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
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

func runBin(bin string, stdin io.Reader, args ...string) (stdout, stderr string, exitCode int) {
	cmd := exec.Command(bin, args...)
	cmd.Stdin = stdin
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

	t.Run("UsageHelpAndExitCodes", func(t *testing.T) {
		for _, args := range [][]string{
			{},
			{"unknown-cmd"},
			{"upgrade"},
			{"spec"},
			{"gen"},
			{"diff"},
			{"convert"},
			{"convert", "-badflag"},
			{"convert", "-to", "openapi@3.2", "stray.json"},
			{"generate", "-badflag"},
			{"generate", "stray.json"},
		} {
			stdout, stderr, code := runBin(bin, nil, args...)
			if code != 2 {
				t.Fatalf("args=%v: exit=%d, want 2 (stderr=%q)", args, code, stderr)
			}
			if stdout != "" {
				t.Fatalf("args=%v: expected empty stdout, got %q", args, stdout)
			}
			if !strings.Contains(stderr, "Usage:") || !strings.Contains(stderr, "apic generate") || strings.Contains(stderr, "apic diff") {
				t.Fatalf("args=%v: unexpected Usage on stderr: %q", args, stderr)
			}
		}

		for _, helpArgs := range [][]string{{"help"}, {"-h"}, {"--help"}, {"convert", "-h"}, {"generate", "--help"}} {
			stdout, stderr, code := runBin(bin, nil, helpArgs...)
			if code != 0 || stdout != "" || !strings.Contains(stderr, "Usage:") {
				t.Fatalf("args=%v: code=%d stdout=%q stderr=%q", helpArgs, code, stdout, stderr)
			}
		}
	})

	t.Run("VersionFlags", func(t *testing.T) {
		for _, arg := range []string{"version", "-v", "--version"} {
			stdout, stderr, code := runBin(bin, nil, arg)
			if code != 0 || stderr != "" || !strings.HasPrefix(stdout, "apic ") {
				t.Fatalf("%s: code=%d stdout=%q stderr=%q", arg, code, stdout, stderr)
			}
		}
	})

	t.Run("ConvertGenerateFlagMatrixAndDeterminism", func(t *testing.T) {
		tmp := t.TempDir()
		inPath := filepath.Join(tmp, "swagger.json")
		upJSON := filepath.Join(tmp, "openapi.json")
		upJSON2 := filepath.Join(tmp, "openapi2.json")
		upYAML := filepath.Join(tmp, "openapi.yaml")
		upYML := filepath.Join(tmp, "openapi31.yml")
		modDir := filepath.Join(tmp, "sdkmod")
		_ = os.MkdirAll(modDir, 0o755)
		_ = os.WriteFile(filepath.Join(modDir, "go.mod"), []byte("module example.com/clisdk\n\ngo 1.26\n"), 0o600)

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
				},
				"AuditEntry": {
					"type": "object",
					"required": ["msg"],
					"properties": {
						"msg": { "type": "string" }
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
				},
				"/audits": {
					"get": {
						"operationId": "listAudits",
						"responses": {
							"200": { "description": "ok", "schema": { "type": "array", "items": { "$ref": "#/definitions/AuditEntry" } } }
						}
					}
				}
			}
		}`
		_ = os.WriteFile(inPath, []byte(swag), 0o600)

		// Strict 3.2: apic generate rejects raw Swagger 2.0 directly
		stdout, stderr, code := runBin(bin, nil, "generate", "-in", inPath, "-out", filepath.Join(tmp, "bad.go"))
		if code != 1 || stdout != "" || !strings.Contains(stderr, "apic convert -to openapi@3.2") {
			t.Fatalf("expected strict 3.2 rejection on Swagger 2.0: code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}

		// Convert to .json, .yaml, and 3.1 .yml + verify idempotency
		stdout, stderr, code = runBin(bin, nil, "convert", "-to", "openapi@3.2", "-in", inPath, "-out", upJSON)
		if code != 0 || stdout != "" || !strings.Contains(stderr, "target=openapi@3.2.1") {
			t.Fatalf("convert JSON #1 failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		_, stderr, code = runBin(bin, nil, "convert", "-to", "openapi@3.2", "-in", upJSON, "-out", upJSON2)
		if code != 0 {
			t.Fatalf("convert JSON #2 failed: code=%d stderr=%q", code, stderr)
		}
		_, stderr, code = runBin(bin, nil, "convert", "-to", "openapi@3.2", "-in", inPath, "-out", upYAML)
		if code != 0 {
			t.Fatalf("convert YAML failed: code=%d stderr=%q", code, stderr)
		}
		_, stderr, code = runBin(bin, nil, "convert", "-to", "openapi@3.1", "-in", upYAML, "-out", upYML)
		if code != 0 || !strings.Contains(stderr, "target=openapi@3.1.1") {
			t.Fatalf("convert 3.1 YML failed: code=%d stderr=%q", code, stderr)
		}
		b1, _ := os.ReadFile(upJSON)
		b2, _ := os.ReadFile(upJSON2)
		if !bytes.Equal(b1, b2) {
			t.Fatalf("convert not idempotent across CLI invocations")
		}

		// Stdin -> convert -> stdout -> generate -> stdout pipe round-trip
		pipedSpec, stderr, code := runBin(bin, strings.NewReader(swag), "convert", "-to", "openapi@3.2")
		if code != 0 || !json.Valid([]byte(pipedSpec)) {
			t.Fatalf("piped convert failed: code=%d stderr=%q", code, stderr)
		}
		pipedGo, stderr, code := runBin(bin, strings.NewReader(pipedSpec), "generate", "-pkg", "clisdk")
		if code != 0 || !strings.Contains(pipedGo, "package clisdk") {
			t.Fatalf("piped generate failed: code=%d stderr=%q", code, stderr)
		}

		// Generate from JSON and YAML inputs and verify byte-for-byte identical Go output
		genFromJSON := filepath.Join(modDir, "sdk_gen.go")
		genFromYAML := filepath.Join(tmp, "sdk_from_yaml.go")
		stdout, stderr, code = runBin(bin, nil, "generate", "-in", upJSON, "-out", genFromJSON, "-pkg", "clisdk")
		if code != 0 || stdout != "" || !strings.Contains(stderr, "generated Go SDK") {
			t.Fatalf("generate JSON failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		_, stderr, code = runBin(bin, nil, "generate", "-in", upYAML, "-out", genFromYAML, "-pkg", "clisdk")
		if code != 0 {
			t.Fatalf("generate YAML failed: code=%d stderr=%q", code, stderr)
		}
		g1, _ := os.ReadFile(genFromJSON)
		g2, _ := os.ReadFile(genFromYAML)
		if !bytes.Equal(g1, g2) || !bytes.Equal(g1, []byte(pipedGo)) {
			t.Fatalf("generate output not deterministic across JSON, YAML, and stdin pipe invocations")
		}

		// Generate every -components & -methods combination into subpackages and compile all together
		subTargets := []struct {
			pkg   string
			args  []string
			prune string
		}{
			{"cnone", []string{"-components", "none"}, "NewClient"},
			{"cclient", []string{"-components", "client"}, "NewServer"},
			{"cserver", []string{"-components", "server"}, "NewClient"},
			{"cwebhook", []string{"-components", "webhook"}, "NewClient"},
			{"cboth", []string{"-components", "client,server"}, ""},
			{"morder", []string{"-methods", "getOrder"}, "AuditEntry"},
			{"maudit", []string{"-components", "client", "-methods", "listAudits"}, "Order"},
		}
		for _, st := range subTargets {
			outFile := filepath.Join(modDir, st.pkg, st.pkg+"_gen.go")
			args := append([]string{"generate", "-in", upJSON, "-out", outFile, "-pkg", st.pkg}, st.args...)
			if _, stderr, code = runBin(bin, nil, args...); code != 0 {
				t.Fatalf("generate %s failed: code=%d stderr=%q", st.pkg, code, stderr)
			}
			rawGo, _ := os.ReadFile(outFile)
			if st.prune != "" && strings.Contains(string(rawGo), st.prune) {
				t.Fatalf("%s: expected %q to be pruned", st.pkg, st.prune)
			}
		}

		for _, goArgs := range [][]string{{"vet", "./..."}, {"build", "./..."}} {
			cmd := exec.Command("go", goArgs...)
			cmd.Dir = modDir
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("go %v on CLI-generated matrix failed: %v\n%s", goArgs, err, out)
			}
		}
	})
}
