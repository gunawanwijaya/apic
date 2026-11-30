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

	t.Run("UsageAndExitCode2", func(t *testing.T) {
		for _, args := range [][]string{{}, {"unknown-cmd"}, {"upgrade"}, {"spec"}, {"gen"}, {"diff"}, {"convert"}} {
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
	})

	t.Run("VersionFlags", func(t *testing.T) {
		for _, arg := range []string{"version", "-v", "--version"} {
			stdout, stderr, code := runBin(bin, nil, arg)
			if code != 0 || stderr != "" || !strings.HasPrefix(stdout, "apic ") {
				t.Fatalf("%s: code=%d stdout=%q stderr=%q", arg, code, stdout, stderr)
			}
		}
	})

	t.Run("ConvertGeneratePipeAndDeterminism", func(t *testing.T) {
		tmp := t.TempDir()
		inPath := filepath.Join(tmp, "swagger.json")
		upPath := filepath.Join(tmp, "openapi.json")
		upPath2 := filepath.Join(tmp, "openapi2.json")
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
		_ = os.WriteFile(inPath, []byte(swag), 0o600)

		// Strict 3.2: apic generate rejects raw Swagger 2.0 directly
		stdout, stderr, code := runBin(bin, nil, "generate", "-in", inPath, "-out", filepath.Join(tmp, "bad.go"))
		if code != 1 || stdout != "" || !strings.Contains(stderr, "apic convert -to openapi@3.2") {
			t.Fatalf("expected strict 3.2 rejection on Swagger 2.0: code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}

		// Convert twice and verify idempotency + structured stderr logs (stdout empty when -out file)
		stdout, stderr, code = runBin(bin, nil, "convert", "-to", "openapi@3.2", "-in", inPath, "-out", upPath)
		if code != 0 || stdout != "" || !strings.Contains(stderr, "target=openapi@3.2.1") {
			t.Fatalf("convert #1 failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		_, stderr, code = runBin(bin, nil, "convert", "-to", "openapi@3.2", "-in", upPath, "-out", upPath2)
		if code != 0 {
			t.Fatalf("convert #2 failed: code=%d stderr=%q", code, stderr)
		}
		b1, _ := os.ReadFile(upPath)
		b2, _ := os.ReadFile(upPath2)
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

		// Generate full SDK twice and verify byte-identical output + clean go vet/build
		gen1 := filepath.Join(modDir, "sdk_gen.go")
		gen2 := filepath.Join(tmp, "sdk_gen_copy.go")
		stdout, stderr, code = runBin(bin, nil, "generate", "-in", upPath, "-out", gen1, "-pkg", "clisdk")
		if code != 0 || stdout != "" || !strings.Contains(stderr, "generated Go SDK") {
			t.Fatalf("generate #1 failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		_, stderr, code = runBin(bin, nil, "generate", "-in", upPath, "-out", gen2, "-pkg", "clisdk")
		if code != 0 {
			t.Fatalf("generate #2 failed: code=%d stderr=%q", code, stderr)
		}
		g1, _ := os.ReadFile(gen1)
		g2, _ := os.ReadFile(gen2)
		if !bytes.Equal(g1, g2) || !bytes.Equal(g1, []byte(pipedGo)) {
			t.Fatalf("generate output not deterministic across file & pipe invocations")
		}

		contractFile := filepath.Join(modDir, "contract", "contract_gen.go")
		_, stderr, code = runBin(bin, nil, "generate", "-in", upPath, "-out", contractFile, "-pkg", "contract", "-components", "none")
		if code != 0 {
			t.Fatalf("generate contract failed: code=%d stderr=%q", code, stderr)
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
}
