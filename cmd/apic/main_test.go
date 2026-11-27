package main

import (
	"os"
	"path/filepath"
	"testing"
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
	if err := runGen([]string{"-in", specPath, "-out", genPath, "-pkg", "demo", "-components", "types,client,webhook,mock", "-methods", "getMe"}); err != nil {
		t.Fatalf("runGen: %v", err)
	}
	if _, err := os.Stat(genPath); err != nil {
		t.Fatalf("expected generated file: %v", err)
	}

	if err := runSpec([]string{"-format", "bad-format"}); err == nil {
		t.Fatal("expected error for unsupported format")
	}
}
