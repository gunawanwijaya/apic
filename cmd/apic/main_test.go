//go:build !wasm

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
)

func TestConvertGeneratePipesStrict32AndComponents(t *testing.T) {
	tmp := t.TempDir()
	specPath := filepath.Join(tmp, "openapi.json")
	specJSON := `{
  "openapi": "3.2.1",
  "info": { "title": "Demo Bot", "version": "1.0.0" },
  "paths": {
    "/getMe": {
      "post": {
        "operationId": "getMe",
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": { "$ref": "#/components/schemas/User" }
              }
            }
          }
        }
      }
    },
    "/ping": {
      "get": {
        "operationId": "ping",
        "responses": { "204": { "description": "No Content" } }
      }
    }
  },
  "components": {
    "schemas": {
      "User": {
        "type": "object",
        "required": ["id"],
        "properties": {
          "id": { "type": "integer", "format": "int64" }
        }
      }
    }
  }
}`
	if err := os.WriteFile(specPath, []byte(specJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	// Convert to OpenAPI 3.1 YAML
	spec31YAML := filepath.Join(tmp, "nested", "openapi31.yaml")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"convert", "-to", "openapi@3.1", "-in", specPath, "-out", spec31YAML}, nil, &stdout, &stderr); code != 0 {
		t.Fatalf("convert -to openapi@3.1 failed: code=%d stderr=%s", code, stderr.String())
	}
	raw31, _ := os.ReadFile(spec31YAML)
	if !strings.Contains(string(raw31), "openapi: 3.1.1") {
		t.Fatalf("expected OpenAPI 3.1.1 YAML, got:\n%s", string(raw31))
	}

	// Strict 3.2 check: apic generate rejects 3.1.1 YAML
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", "-in", spec31YAML, "-out", filepath.Join(tmp, "fail.go")}, nil, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "apic convert -to openapi@3.2") {
		t.Fatalf("expected strict 3.2 rejection with convert hint, got code=%d stderr=%s", code, stderr.String())
	}

	// Pipe: YAML stdin -> convert -to openapi@3.2 -> generate stdin with trimmed/deduped -methods -> stdout Go SDK
	var convertedBuf, genBuf bytes.Buffer
	stderr.Reset()
	if code := run([]string{"convert", "-to", "openapi@3.2", "-in", "-", "-out", "-"}, bytes.NewReader(raw31), &convertedBuf, &stderr); code != 0 {
		t.Fatalf("pipe convert failed: code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(convertedBuf.String(), "openapi: 3.2.1") {
		t.Fatalf("expected sniffed YAML on stdout, got:\n%s", convertedBuf.String())
	}
	stderr.Reset()
	if code := run([]string{"generate", "-in", "-", "-out", "-", "-pkg", "demo", "-components", "client, webhook", "-methods", " getMe , getMe "}, &convertedBuf, &genBuf, &stderr); code != 0 {
		t.Fatalf("pipe generate failed: code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(genBuf.String(), "package demo") || strings.Contains(genBuf.String(), "Ping(") {
		t.Fatalf("expected filtered Go SDK on stdout, got:\n%s", genBuf.String())
	}

	// Pipe JSON stdin -> convert -to openapi@3.2 -> JSON stdout
	var jsonOut bytes.Buffer
	stderr.Reset()
	if code := run([]string{"convert", "-to", "openapi@3.2"}, strings.NewReader(specJSON), &jsonOut, &stderr); code != 0 {
		t.Fatalf("pipe JSON convert failed: code=%d stderr=%s", code, stderr.String())
	}
	if !strings.HasPrefix(strings.TrimSpace(jsonOut.String()), "{") {
		t.Fatalf("expected JSON on stdout, got:\n%s", jsonOut.String())
	}

	// Component & method flag validation
	genPath := filepath.Join(tmp, "sdk_gen.go")
	for _, badComp := range []string{"invalid", "none,client", " , "} {
		if code := run([]string{"generate", "-in", specPath, "-out", genPath, "-components", badComp}, nil, &stdout, &stderr); code != 1 {
			t.Fatalf("expected error for -components %q, got %d", badComp, code)
		}
	}
	if code := run([]string{"generate", "-in", specPath, "-out", genPath, "-methods", " , "}, nil, &stdout, &stderr); code != 1 {
		t.Fatalf("expected error for empty -methods, got %d", code)
	}
	if code := run([]string{"generate", "-in", specPath, "-out", genPath, "-components", "none"}, nil, &stdout, &stderr); code != 0 {
		t.Fatalf("generate -components none failed: %d", code)
	}
}

func TestUnifiedResolverScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell script test")
	}
	tmp := t.TempDir()
	logFile := filepath.Join(tmp, "targets.txt")
	scriptPath := filepath.Join(tmp, "resolve.sh")
	script := "#!/bin/sh\nset -eu\necho \"$1\" >> " + logFile + "\ncat <<'EOF'\ntype: object\nproperties:\n  id:\n    type: string\nEOF\n"
	if err := os.WriteFile(scriptPath, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}

	failScriptPath := filepath.Join(tmp, "fail.sh")
	if err := os.WriteFile(failScriptPath, []byte("#!/bin/sh\necho 'auth denied' >&2\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	rootSpec := "openapi: 3.2.1\ninfo:\n  title: Composite\n  version: '1.0'\npaths:\n  /x:\n    get:\n      operationId: getX\n      responses:\n        200:\n          content:\n            application/json:\n              schema:\n                \x24ref: './schemas/item.yaml'\n"
	inPath := filepath.Join(tmp, "root.yaml")
	outPath := filepath.Join(tmp, "bundled.json")
	genOutPath := filepath.Join(tmp, "gen.go")
	_ = os.WriteFile(inPath, []byte(rootSpec), 0o600)

	var stdout, stderr bytes.Buffer
	// Implicit local directory resolution must fail closed without -resolver
	if code := run([]string{"convert", "-to", "openapi@3.2", "-in", inPath, "-out", outPath}, nil, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "requires a resolver") {
		t.Fatalf("expected missing resolver error, got code=%d stderr=%s", code, stderr.String())
	}

	stderr.Reset()
	if code := run([]string{"convert", "-to", "openapi@3.2", "-in", inPath, "-out", outPath, "-resolver", "builtin"}, nil, &stdout, &stderr); code != 1 {
		t.Fatalf("expected builtin rejection, got code=%d stderr=%s", code, stderr.String())
	}

	stderr.Reset()
	if code := run([]string{"convert", "-to", "openapi@3.2", "-in", inPath, "-out", outPath, "-resolver", failScriptPath}, nil, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "auth denied") {
		t.Fatalf("expected failing script stderr message, got code=%d stderr=%s", code, stderr.String())
	}

	if code := run([]string{"convert", "-to", "openapi@3.2", "-in", inPath, "-out", outPath, "-resolver", scriptPath}, nil, &stdout, &stderr); code != 0 {
		t.Fatalf("convert with -resolver failed: code=%d stderr=%s", code, stderr.String())
	}
	if code := run([]string{"generate", "-in", inPath, "-out", genOutPath, "-resolver", scriptPath}, nil, &stdout, &stderr); code != 0 {
		t.Fatalf("generate with -resolver failed: code=%d stderr=%s", code, stderr.String())
	}
	b, _ := os.ReadFile(logFile)
	if got := strings.TrimSpace(string(b)); got != "schemas/item.yaml\nschemas/item.yaml" {
		t.Fatalf("unexpected resolver targets: %q", got)
	}
}

func TestCLIDispatchErrorsAndHelpers(t *testing.T) {
	tmp := t.TempDir()
	validPath := filepath.Join(tmp, "valid.json")
	badPath := filepath.Join(tmp, "bad.json")
	missingPath := filepath.Join(tmp, "missing.json")
	outPath := filepath.Join(tmp, "out.json")

	_ = os.WriteFile(validPath, []byte(`{"openapi":"3.1.0","info":{"title":"Demo","version":"1.0.0"},"paths":{}}`), 0o600)
	_ = os.WriteFile(badPath, []byte(`{not-json`), 0o600)

	cases := []struct {
		name     string
		args     []string
		wantCode int
	}{
		{"no-args", nil, 2},
		{"unknown-cmd", []string{"bogus"}, 2},
		{"removed-gen-short", []string{"gen"}, 2},
		{"removed-diff", []string{"diff"}, 2},
		{"help", []string{"--help"}, 0},
		{"convert-help", []string{"convert", "-h"}, 0},
		{"generate-help", []string{"generate", "--help"}, 0},
		{"version", []string{"version"}, 0},
		{"convert-missing-to", []string{"convert", "-in", validPath}, 2},
		{"convert-bad-to-token", []string{"convert", "-to", "openapi3.2", "-in", validPath}, 2},
		{"convert-bad-flag", []string{"convert", "-nope"}, 2},
		{"convert-extra-arg", []string{"convert", "-to", "openapi@3.2", validPath}, 2},
		{"generate-bad-flag", []string{"generate", "-nope"}, 2},
		{"generate-extra-arg", []string{"generate", validPath}, 2},
		{"convert-bad-proto", []string{"convert", "-to", "proto@3", "-in", validPath}, 1},
		{"convert-bad-ext", []string{"convert", "-to", "openapi@3.2", "-in", validPath, "-out", filepath.Join(tmp, "x.txt")}, 1},
		{"convert-missing-in", []string{"convert", "-to", "openapi@3.2", "-in", missingPath, "-out", outPath}, 1},
		{"convert-bad-json", []string{"convert", "-to", "openapi@3.2", "-in", badPath, "-out", outPath}, 1},
		{"generate-missing", []string{"generate", "-in", missingPath}, 1},
		{"generate-bad-json", []string{"generate", "-in", badPath}, 1},
		{"generate-builtin-resolver", []string{"generate", "-in", validPath, "-resolver", "builtin"}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var outBuf, errBuf bytes.Buffer
			if got := run(tc.args, strings.NewReader(""), &outBuf, &errBuf); got != tc.wantCode {
				t.Fatalf("run(%v) = %d, want %d (stderr=%q)", tc.args, got, tc.wantCode, errBuf.String())
			}
		})
	}

	var lbBuf bytes.Buffer
	lb := &limitedBuffer{buf: &lbBuf, limit: 4}
	_, _ = lb.Write([]byte("abcdef"))
	_, _ = lb.Write([]byte("gh"))
	if lbBuf.String() != "abcd" {
		t.Fatalf("limitedBuffer = %q, want %q", lbBuf.String(), "abcd")
	}
}

func TestFormatVersion(t *testing.T) {
	info := &debug.BuildInfo{
		GoVersion: "go1.26.0",
		Main:      debug.Module{Version: "v0.7.1"},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "0123456789abcdef9999"},
			{Key: "vcs.modified", Value: "true"},
		},
	}
	if got := formatVersion(info, true); got != "apic v0.7.1 (0123456789ab-dirty, go1.26.0)" {
		t.Fatalf("got %q", got)
	}
	if fallback := formatVersion(nil, false); !strings.HasPrefix(fallback, "apic dev (") {
		t.Fatalf("unexpected fallback: %q", fallback)
	}
}

func TestCLIConvertPartialAndGraph(t *testing.T) {
	tmp := t.TempDir()
	inPath := filepath.Join(tmp, "frag.xsd")
	outPath := filepath.Join(tmp, "out.json")
	graphPath := filepath.Join(tmp, "dag.json")
	genPath := filepath.Join(tmp, "models_gen.go")

	frag := `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/v2" xmlns:cmn="http://ex.test/cmn">
  <xs:import namespace="http://ex.test/cmn" schemaLocation="Common.xsd"/>
  <xs:complexType name="Broken"><xs:sequence><xs:element name="x" type="cmn:Money"/></xs:sequence></xs:complexType>
  <xs:complexType name="Healthy"><xs:sequence><xs:element name="id" type="xs:string"/></xs:sequence></xs:complexType>
</xs:schema>`
	if err := os.WriteFile(inPath, []byte(frag), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"convert", "-to", "openapi@3.2", "-partial", "-in", inPath, "-out", outPath, "-graph", graphPath}, nil, &stdout, &stderr); code != 0 {
		t.Fatalf("convert -partial failed: code=%d stderr=%s", code, stderr.String())
	}
	graphBytes, err := os.ReadFile(graphPath)
	if err != nil || !strings.Contains(string(graphBytes), `"Common.xsd"`) {
		t.Fatalf("expected dag.json with Common.xsd, got err=%v body=%s", err, string(graphBytes))
	}
	if code := run([]string{"generate", "-in", outPath, "-out", genPath, "-pkg", "models", "-components", "none"}, nil, &stdout, &stderr); code != 0 {
		t.Fatalf("generate -components none on partial XSD spec failed: code=%d stderr=%s", code, stderr.String())
	}
	genBytes, err := os.ReadFile(genPath)
	if err != nil || !strings.Contains(string(genBytes), "type Healthy struct") {
		t.Fatalf("expected Healthy struct in generated Go, got err=%v body=%s", err, string(genBytes))
	}
}
