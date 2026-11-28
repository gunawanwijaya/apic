package openapi_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestMultiFileMixedYAMLJSONBundleAndCycles(t *testing.T) {
	dir := t.TempDir()

	// Root OpenAPI 3.0 YAML spec referencing external PathItem, mounted top-level schema,
	// cross-file cyclic schemas, and a JSON shard.
	rootYAML := strings.Join([]string{
		"openapi: 3.0.3",
		"info:",
		"  title: MultiFile Store",
		"  version: '1.0.0'",
		"paths:",
		"  /users/{id}:",
		"    \x24ref: './paths/users.yaml'",
		"components:",
		"  schemas:",
		"    Account:",
		"      \x24ref: './schemas/account.yaml'",
		"    NodeA:",
		"      \x24ref: './schemas/node_a.yaml'",
	}, "\n")

	usersPathYAML := strings.Join([]string{
		"parameters:",
		"  - \x24ref: '../common/params.yaml#/UserID'",
		"get:",
		"  operationId: getUser",
		"  responses:",
		"    200:",
		"      description: User found",
		"      content:",
		"        application/json:",
		"          schema:",
		"            \x24ref: '../schemas/account.yaml'",
		"    404:",
		"      \x24ref: '../common/errors.json#/responses/NotFound'",
	}, "\n")

	paramsYAML := strings.Join([]string{
		"UserID:",
		"  name: id",
		"  in: path",
		"  required: true",
		"  schema:",
		"    type: string",
		"    format: uuid",
	}, "\n")

	accountYAML := strings.Join([]string{
		"type: object",
		"required: [id, address, root]",
		"properties:",
		"  id:",
		"    type: string",
		"  nick:",
		"    type: string",
		"    nullable: true",
		"  address:",
		"    \x24ref: '../common/errors.json#/schemas/Address'",
		"  root:",
		"    \x24ref: './node_a.yaml'",
	}, "\n")

	nodeAYAML := strings.Join([]string{
		"type: object",
		"required: [name]",
		"properties:",
		"  name:",
		"    type: string",
		"  next:",
		"    \x24ref: './node_b.yaml'",
	}, "\n")

	nodeBYAML := strings.Join([]string{
		"type: object",
		"properties:",
		"  back:",
		"    \x24ref: './node_a.yaml'",
		"  meta:",
		"    \x24ref: '#/localMeta'",
		"localMeta:",
		"  type: object",
		"  properties:",
		"    tag:",
		"      type: string",
	}, "\n")

	errorsJSON := strings.ReplaceAll(`{
  "schemas": {
    "Address": {
      "type": "object",
      "required": ["city"],
      "properties": {
        "city": { "type": "string" }
      }
    },
    "ErrBody": {
      "type": "object",
      "required": ["message"],
      "properties": {
        "message": { "type": "string" }
      }
    }
  },
  "responses": {
    "NotFound": {
      "description": "Not found",
      "content": {
        "application/json": {
          "schema": { "REF_KEY": "#/schemas/ErrBody" }
        }
      }
    }
  }
}`, "REF_KEY", "\x24ref")

	writeFile(t, filepath.Join(dir, "openapi.yaml"), rootYAML)
	writeFile(t, filepath.Join(dir, "paths", "users.yaml"), usersPathYAML)
	writeFile(t, filepath.Join(dir, "common", "params.yaml"), paramsYAML)
	writeFile(t, filepath.Join(dir, "common", "errors.json"), errorsJSON)
	writeFile(t, filepath.Join(dir, "schemas", "account.yaml"), accountYAML)
	writeFile(t, filepath.Join(dir, "schemas", "node_a.yaml"), nodeAYAML)
	writeFile(t, filepath.Join(dir, "schemas", "node_b.yaml"), nodeBYAML)

	opts := openapi.UpgradeOptions{BaseDir: dir}
	doc, err := openapi.ParseAndUpgrade([]byte(rootYAML), opts)
	if err != nil {
		t.Fatalf("ParseAndUpgrade multi-file: %v", err)
	}
	if doc.OpenAPI != openapi.Version32 {
		t.Fatalf("got version %q, want %q", doc.OpenAPI, openapi.Version32)
	}

	pi := doc.Paths["/users/{id}"]
	if pi == nil || pi.Get == nil || pi.Get.OperationID != "getUser" {
		t.Fatalf("expected bundled PathItem getUser, got %+v", pi)
	}
	if len(pi.Parameters) != 1 || pi.Parameters[0].Name != "id" {
		t.Fatalf("expected bundled UserID parameter, got %+v", pi.Parameters)
	}
	if respSchema := pi.Get.Responses["200"].Content["application/json"].Schema; respSchema == nil || respSchema.Ref != "#/components/schemas/Account" {
		t.Fatalf("expected 200 schema ref #/components/schemas/Account, got %+v", respSchema)
	}
	if errSchema := pi.Get.Responses["404"].Content["application/json"].Schema; errSchema == nil || errSchema.Ref != "#/components/schemas/ErrBody" {
		t.Fatalf("expected 404 schema ref #/components/schemas/ErrBody, got %+v", errSchema)
	}

	// Verify 3.0 nullable was upgraded inside external shard
	acct := doc.Components.Schemas["Account"]
	if acct == nil || !acct.Properties["nick"].Nullable {
		t.Fatalf("expected Account.nick nullable upgraded, got %+v", acct)
	}
	// Verify cross-file cycle NodeA -> NodeB -> NodeA and local shard ref localMeta hoisted cleanly
	if doc.Components.Schemas["NodeA"] == nil || doc.Components.Schemas["NodeB"] == nil || doc.Components.Schemas["LocalMeta"] == nil {
		t.Fatalf("expected NodeA, NodeB, LocalMeta in schemas, got keys: %v", doc.Components.Schemas)
	}
	if got := doc.Components.Schemas["NodeB"].Properties["back"].Ref; got != "#/components/schemas/NodeA" {
		t.Fatalf("NodeB.back ref = %q, want #/components/schemas/NodeA", got)
	}

	// Verify byte-for-byte determinism across repeated UpgradeBytes runs
	baseBytes, err := openapi.UpgradeBytes([]byte(rootYAML), opts)
	if err != nil {
		t.Fatalf("UpgradeBytes: %v", err)
	}
	for i := range 8 {
		again, err := openapi.UpgradeBytes([]byte(rootYAML), opts)
		if err != nil {
			t.Fatalf("UpgradeBytes run %d: %v", i, err)
		}
		if !bytes.Equal(baseBytes, again) {
			t.Fatalf("nondeterministic bundle output on run %d", i)
		}
	}
}

func TestBundleSwagger2YAMLShard(t *testing.T) {
	dir := t.TempDir()
	root := strings.Join([]string{
		"swagger: '2.0'",
		"info:",
		"  title: SwagYAML",
		"  version: '1.0'",
		"paths:",
		"  /pets:",
		"    get:",
		"      operationId: listPets",
		"      responses:",
		"        200:",
		"          description: ok",
		"          schema:",
		"            type: array",
		"            items:",
		"              \x24ref: './pet.yaml'",
	}, "\n")
	pet := "type: object\nrequired: [name]\nproperties:\n  name:\n    type: string\n"
	writeFile(t, filepath.Join(dir, "pet.yaml"), pet)

	doc, err := openapi.ParseAndUpgrade([]byte(root), openapi.UpgradeOptions{BaseDir: dir})
	if err != nil {
		t.Fatalf("ParseAndUpgrade Swagger 2 YAML shard: %v", err)
	}
	if doc.Components.Schemas["Pet"] == nil {
		t.Fatalf("expected Pet schema hoisted from Swagger 2 external ref")
	}
}

func TestBundleRemoteRefsAndErrors(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/schemas/item.yaml", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("type: object\nproperties:\n  tag:\n    \x24ref: './tag.json#/Tag'\n"))
	})
	mux.HandleFunc("/schemas/tag.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"Tag":{"type":"string"}}`))
	})
	ts := httptest.NewServer(mux)
	defer ts.Close()

	remoteSpec := "openapi: 3.2.1\ninfo:\n  title: Remote\n  version: '1.0'\npaths:\n  /i:\n    get:\n      operationId: getI\n      responses:\n        200:\n          content:\n            application/json:\n              schema:\n                \x24ref: '" + ts.URL + "/schemas/item.yaml'\n"

	// Disabled by default
	if _, err := openapi.ParseAndUpgrade([]byte(remoteSpec), openapi.UpgradeOptions{}); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("expected remote disabled error, got %v", err)
	}
	// Enabled via AllowRemote
	doc, err := openapi.ParseAndUpgrade([]byte(remoteSpec), openapi.UpgradeOptions{AllowRemote: true})
	if err != nil {
		t.Fatalf("ParseAndUpgrade remote: %v", err)
	}
	if doc.Components.Schemas["Item"] == nil || doc.Components.Schemas["Tag"] == nil {
		t.Fatalf("expected Item and relative remote Tag hoisted, got %+v", doc.Components.Schemas)
	}

	// Error cases
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "cycleA.yaml"), "\x24ref: './cycleB.yaml'\n")
	writeFile(t, filepath.Join(dir, "cycleB.yaml"), "\x24ref: './cycleA.yaml'\n")
	writeFile(t, filepath.Join(dir, "arr.json"), `[{"ok":true}]`)

	errCases := []struct {
		name    string
		spec    string
		opts    openapi.UpgradeOptions
		wantErr string
	}{
		{
			name:    "missing-basedir",
			spec:    "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: './a.yaml'\n",
			opts:    openapi.UpgradeOptions{},
			wantErr: "requires BaseDir",
		},
		{
			name:    "circular-pathitem",
			spec:    "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: './cycleA.yaml'\n",
			opts:    openapi.UpgradeOptions{BaseDir: dir},
			wantErr: "circular external",
		},
		{
			name:    "bad-pointer",
			spec:    "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: './arr.json#/99'\n",
			opts:    openapi.UpgradeOptions{BaseDir: dir},
			wantErr: "out of range",
		},
		{
			name:    "bad-scheme",
			spec:    "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: 'ftp://example.com/a.yaml'\n",
			opts:    openapi.UpgradeOptions{BaseDir: dir},
			wantErr: "unsupported URI scheme",
		},
	}
	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := openapi.ParseAndUpgrade([]byte(tc.spec), tc.opts); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got err=%v, want %q", err, tc.wantErr)
			}
		})
	}
}
