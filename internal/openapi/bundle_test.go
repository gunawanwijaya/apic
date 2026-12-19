package openapi_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func mapResolver(files map[string]string, calls *int) openapi.Resolver {
	return func(_ context.Context, target string) ([]byte, error) {
		if calls != nil {
			*calls++
		}
		body, ok := files[target]
		if !ok {
			return nil, fmt.Errorf("not found: %s", target)
		}
		return []byte(body), nil
	}
}

func TestBundleMultiFileYAMLAndJSON(t *testing.T) {
	rootYAML := strings.Join([]string{
		"openapi: 3.0.3",
		"info:",
		"  title: Modular API",
		"  version: '1.0.0'",
		"paths:",
		"  /users/{id}:",
		"    \x24ref: './paths/users.yaml'",
		"components:",
		"  schemas:",
		"    LocalMeta:",
		"      type: object",
		"      properties:",
		"        note:",
		"          \x24ref: './schemas/node_a.yaml'",
	}, "\n")

	files := map[string]string{
		"paths/users.yaml": strings.Join([]string{
			"parameters:",
			"  - \x24ref: '../common/params.yaml#/UserID'",
			"get:",
			"  operationId: getUser",
			"  responses:",
			"    200:",
			"      description: ok",
			"      content:",
			"        application/json:",
			"          schema:",
			"            \x24ref: '../schemas/account.yaml#/Account'",
			"    404:",
			"      description: missing",
			"      content:",
			"        application/json:",
			"          schema:",
			"            \x24ref: '../common/errors.json#/ErrBody'",
		}, "\n"),
		"common/params.yaml": strings.Join([]string{
			"UserID:",
			"  name: id",
			"  in: path",
			"  required: true",
			"  schema:",
			"    type: string",
		}, "\n"),
		"common/errors.json": `{"ErrBody":{"type":"object","required":["code"],"properties":{"code":{"type":"string"}}}}`,
		"schemas/account.yaml": strings.Join([]string{
			"Account:",
			"  type: object",
			"  required: [id]",
			"  properties:",
			"    id:",
			"      type: string",
			"    nick:",
			"      type: string",
			"      nullable: true",
			"    node:",
			"      \x24ref: './node_a.yaml'",
		}, "\n"),
		"schemas/node_a.yaml": strings.Join([]string{
			"type: object",
			"properties:",
			"  next:",
			"    \x24ref: './node_b.yaml'",
		}, "\n"),
		"schemas/node_b.yaml": strings.Join([]string{
			"type: object",
			"properties:",
			"  back:",
			"    \x24ref: './node_a.yaml'",
		}, "\n"),
	}

	opts := openapi.UpgradeOptions{Resolver: mapResolver(files, nil)}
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

	acct := doc.Components.Schemas["Account"]
	if acct == nil || !acct.Properties["nick"].Nullable {
		t.Fatalf("expected Account.nick nullable upgraded, got %+v", acct)
	}
	if doc.Components.Schemas["NodeA"] == nil || doc.Components.Schemas["NodeB"] == nil || doc.Components.Schemas["LocalMeta"] == nil {
		t.Fatalf("expected NodeA, NodeB, LocalMeta in schemas, got keys: %v", doc.Components.Schemas)
	}
	if got := doc.Components.Schemas["NodeB"].Properties["back"].Ref; got != "#/components/schemas/NodeA" {
		t.Fatalf("NodeB.back ref = %q, want #/components/schemas/NodeA", got)
	}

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

func TestBundleSwagger2AndBaseRefDiamond(t *testing.T) {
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
	files := map[string]string{
		"v2/pet.yaml":     "type: object\nrequired: [name]\nproperties:\n  name:\n    \x24ref: '../v1/common.yaml#/Name'\n",
		"v1/common.yaml":  "Name:\n  type: string\n",
		"/abs/extra.yaml": "type: boolean\n",
	}
	calls := 0
	doc, err := openapi.ParseAndUpgrade([]byte(root), openapi.UpgradeOptions{
		BaseRef:  "v2/root.yaml",
		Resolver: mapResolver(files, &calls),
	})
	if err != nil {
		t.Fatalf("ParseAndUpgrade Swagger 2 BaseRef diamond: %v", err)
	}
	if doc.Components.Schemas["Pet"] == nil || doc.Components.Schemas["Name"] == nil {
		t.Fatalf("expected Pet and Name hoisted, got %+v", doc.Components.Schemas)
	}
	if calls != 2 {
		t.Fatalf("expected 2 unique resolver calls, got %d", calls)
	}

	absSpec := "openapi: 3.2.1\ninfo: {title: Abs, version: '1'}\ncomponents:\n  schemas:\n    A:\n      \x24ref: '/abs/extra.yaml'\n"
	if _, err := openapi.ParseStrict32([]byte(absSpec), openapi.UpgradeOptions{Resolver: mapResolver(files, nil)}); err != nil {
		t.Fatalf("absolute ref delegated to resolver failed: %v", err)
	}
}

func TestBundleURLResolverStrict32AndErrors(t *testing.T) {
	remoteFixtures := map[string]string{
		"https://specs.example.test/schemas/item.yaml":    "type: object\nproperties:\n  tag:\n    \x24ref: './tag.json#/Tag'\n  num:\n    \x24ref: './99-code.yaml'\n",
		"https://specs.example.test/schemas/tag.json":     `{"Tag":{"type":"string"}}`,
		"https://specs.example.test/schemas/99-code.yaml": "type: integer\n",
		"cycleA.yaml": "\x24ref: './cycleB.yaml'\n",
		"cycleB.yaml": "\x24ref: './cycleA.yaml'\n",
		"arr.json":    `[{"ok":true}]`,
		"bad.yaml":    "foo: \"unterminated\n",
		"punct.json":  `{"---":{"type":"string"}}`,
		"inside.yaml": "type: object\nproperties:\n  ok:\n    type: boolean\n",
	}
	calls := 0
	res := mapResolver(remoteFixtures, &calls)

	remoteSpec := "openapi: 3.2.1\ninfo:\n  title: Remote\n  version: '1.0'\npaths:\n  /i:\n    get:\n      operationId: getI\n      responses:\n        200:\n          content:\n            application/json:\n              schema:\n                \x24ref: 'https://specs.example.test/schemas/item.yaml#/'\n"

	// Composite schema without resolver must fail closed with explicit guidance
	if _, err := openapi.ParseAndUpgrade([]byte(remoteSpec), openapi.UpgradeOptions{}); err == nil || !strings.Contains(err.Error(), "requires a resolver") {
		t.Fatalf("expected missing resolver error, got %v", err)
	}

	doc, err := openapi.ParseStrict32([]byte(remoteSpec), openapi.UpgradeOptions{Resolver: res})
	if err != nil {
		t.Fatalf("ParseStrict32 remote: %v", err)
	}
	if doc.Components.Schemas["Item"] == nil || doc.Components.Schemas["Tag"] == nil || doc.Components.Schemas["Schema99Code"] == nil {
		t.Fatalf("expected Item, Tag, and Schema99Code hoisted, got %+v", doc.Components.Schemas)
	}
	if calls != 3 {
		t.Fatalf("expected 3 resolver calls, got %d", calls)
	}

	for _, bad := range []string{
		`{"swagger":"2.0","info":{"title":"Old","version":"1"}}`,
		`{"openapi":"3.0.3","info":{"title":"Old","version":"1"}}`,
		`{"openapi":"3.1.0","info":{"title":"Old","version":"1"}}`,
		`{"info":{"title":"NoVer","version":"1"}}`,
	} {
		if _, err := openapi.ParseStrict32([]byte(bad), openapi.UpgradeOptions{}); err == nil {
			t.Fatalf("expected ParseStrict32 to reject %s", bad)
		}
	}

	errCases := []struct {
		name    string
		spec    string
		opts    openapi.UpgradeOptions
		wantErr string
	}{
		{"missing-resolver-local", "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: './a.yaml'\n", openapi.UpgradeOptions{}, "requires a resolver"},
		{"missing-target", "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: './nope.yaml'\n", openapi.UpgradeOptions{Resolver: res}, "not found"},
		{"malformed-yaml", "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: './bad.yaml'\n", openapi.UpgradeOptions{Resolver: res}, "parse external"},
		{"circular-pathitem", "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: './cycleA.yaml'\n", openapi.UpgradeOptions{Resolver: res}, "circular external"},
		{"bad-pointer-syntax", "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: './arr.json#bad'\n", openapi.UpgradeOptions{Resolver: res}, "invalid JSON pointer"},
		{"bad-pointer-index", "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: './arr.json#/99'\n", openapi.UpgradeOptions{Resolver: res}, "out of range"},
		{"pointer-not-found", "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: './arr.json#/0/missing'\n", openapi.UpgradeOptions{Resolver: res}, "not found"},
		{"pointer-non-container", "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: './arr.json#/0/ok/deep'\n", openapi.UpgradeOptions{Resolver: res}, "non-container"},
		{"bad-uri", "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: 'http://[::1'\n", openapi.UpgradeOptions{Resolver: res}, "invalid URI"},
		{"remote-bad-base-url", "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: './a.yaml'\n", openapi.UpgradeOptions{BaseRef: "://bad", Resolver: res}, "invalid base URL"},
		{"remote-bad-rel-url", "openapi: 3.2.1\ninfo: {title: X, version: '1'}\npaths:\n  /a:\n    \x24ref: '%zz'\n", openapi.UpgradeOptions{BaseRef: "https://specs.example.test/openapi.yaml", Resolver: res}, "invalid relative"},
	}
	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := openapi.ParseAndUpgrade([]byte(tc.spec), tc.opts); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got err=%v, want %q", err, tc.wantErr)
			}
		})
	}

	makeSpec := func(ref string) []byte {
		return []byte("openapi: 3.2.1\ninfo: {title: T, version: '1'}\ncomponents:\n  schemas:\n    Inside:\n      type: string\n    S:\n      type: object\n      properties:\n        x:\n          \x24ref: '" + ref + "'\n")
	}

	hugeRes := func(_ context.Context, _ string) ([]byte, error) {
		return make([]byte, (32<<20)+1), nil
	}
	if _, err := openapi.ParseAndUpgrade(makeSpec("./huge.yaml"), openapi.UpgradeOptions{Resolver: hugeRes}); err == nil || !strings.Contains(err.Error(), "exceeds max size") {
		t.Fatalf("huge ref: got err=%v, want exceeds max size", err)
	}

	doc, err = openapi.ParseAndUpgrade(makeSpec("./punct.json#/---"), openapi.UpgradeOptions{Resolver: res})
	if err != nil || doc.Components.Schemas["ExternalSchema"] == nil {
		t.Fatalf("expected ExternalSchema fallback, got %+v err=%v", doc, err)
	}

	doc, err = openapi.ParseAndUpgrade(makeSpec("./inside.yaml"), openapi.UpgradeOptions{Resolver: res})
	if err != nil || doc.Components.Schemas["Inside2"] == nil {
		t.Fatalf("expected collision-resolved Inside2, got %+v err=%v", doc, err)
	}
}

func TestBundlePartialModeFailureGraph(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Fragmented
  version: "1.0.0"
paths:
  /healthy:
    get:
      operationId: getHealthy
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Healthy"
  /broken:
    get:
      operationId: getBroken
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/BrokenParent"
  /brokenPath:
    $ref: "./missing_path.yaml"
webhooks:
  brokenHook:
    $ref: "./missing_hook.yaml"
components:
  schemas:
    Healthy:
      type: object
      properties:
        ok:
          type: boolean
    BrokenLeaf:
      $ref: "./missing_leaf.yaml"
    BrokenParent:
      type: object
      properties:
        leaf:
          $ref: "#/components/schemas/BrokenLeaf"
  responses:
    BrokenResp:
      description: err
      content:
        application/json:
          schema:
            $ref: "#/components/schemas/BrokenLeaf"
`
	if _, err := openapi.UpgradeBytes([]byte(spec), openapi.UpgradeOptions{}); err == nil {
		t.Fatal("expected strict mode to fail closed")
	}

	res, err := openapi.UpgradeBytesWithReport([]byte(spec), openapi.UpgradeOptions{Partial: true})
	if err != nil {
		t.Fatalf("partial UpgradeBytesWithReport failed: %v", err)
	}
	if res.Graph == nil || len(res.Graph.Missing) != 3 {
		t.Fatalf("expected 3 missing refs in failure graph, got %+v", res.Graph)
	}
	doc, err := openapi.ParseStrict32(res.Spec, openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("pruned partial spec must be valid OpenAPI 3.2.1: %v", err)
	}
	if doc.Paths["/healthy"] == nil || doc.Paths["/broken"] != nil || doc.Paths["/brokenPath"] != nil {
		t.Fatalf("unexpected paths after partial pruning: %+v", doc.Paths)
	}
	if doc.Components.Schemas["Healthy"] == nil || doc.Components.Schemas["BrokenLeaf"] != nil || doc.Components.Schemas["BrokenParent"] != nil {
		t.Fatalf("unexpected schemas after partial pruning: %+v", doc.Components.Schemas)
	}
}
