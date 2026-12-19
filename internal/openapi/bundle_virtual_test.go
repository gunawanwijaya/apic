package openapi

import (
	"fmt"
	"strings"
	"testing"
)

func TestBundleVirtualLocalFetcher(t *testing.T) {
	files := map[string][]byte{
		"schemas/pet.yaml":          []byte("type: object\nproperties:\n  owner:\n    $ref: ./common/owner.yaml#/Owner\n"),
		"schemas/common/owner.yaml": []byte("Owner:\n  type: object\n  properties:\n    name:\n      type: string\n"),
	}
	fetcher := func(relPath string) ([]byte, error) {
		raw, ok := files[relPath]
		if !ok {
			return nil, fmt.Errorf("not found: %s", relPath)
		}
		return raw, nil
	}

	rootSpec := []byte(`openapi: 3.1.0
info:
  title: Virtual
  version: 1.0.0
paths:
  /pets:
    get:
      operationId: listPets
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                $ref: ./schemas/pet.yaml
`)

	doc, err := ParseAndUpgrade(rootSpec, UpgradeOptions{LocalFetcher: fetcher})
	if err != nil {
		t.Fatalf("virtual bundle failed: %v", err)
	}
	if doc.OpenAPI != Version32 {
		t.Fatalf("expected %s, got %s", Version32, doc.OpenAPI)
	}
	if len(doc.Components.Schemas) < 2 {
		t.Fatalf("expected hoisted pet and owner schemas, got %d", len(doc.Components.Schemas))
	}

	// Traversal and absolute paths must fail closed
	for _, badRef := range []string{"../secret.yaml", "/etc/passwd", `sub\file.yaml`} {
		badSpec := []byte(fmt.Sprintf("openapi: 3.1.0\ninfo:\n  title: Bad\n  version: 1.0.0\ncomponents:\n  schemas:\n    X:\n      $ref: %q\n", badRef))
		if _, err := UpgradeBytes(badSpec, UpgradeOptions{LocalFetcher: fetcher}); err == nil || !strings.Contains(err.Error(), "escapes virtual root") {
			t.Fatalf("expected virtual root escape error for %q, got %v", badRef, err)
		}
	}

	// Missing virtual file must propagate error
	missingSpec := []byte("openapi: 3.1.0\ninfo:\n  title: Missing\n  version: 1.0.0\ncomponents:\n  schemas:\n    X:\n      $ref: ./schemas/nope.yaml\n")
	if _, err := UpgradeBytes(missingSpec, UpgradeOptions{LocalFetcher: fetcher}); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected missing virtual file error, got %v", err)
	}
}
