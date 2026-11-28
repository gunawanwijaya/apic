package golang

import (
	"testing"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestSchemaHelpersAndInlineUnionBranches(t *testing.T) {
	t.Parallel()

	if unionBranches(nil) != nil {
		t.Fatalf("expected nil unionBranches(nil)")
	}
	if clean, hasNull := splitNullBranches(nil); clean != nil || hasNull {
		t.Fatalf("unexpected splitNullBranches(nil): %v, %v", clean, hasNull)
	}
	if clean, _ := splitNullBranches(&openapi.Schema{OneOf: []*openapi.Schema{nil}}); len(clean) != 0 {
		t.Fatalf("expected nil branch to be skipped, got %v", clean)
	}
	if isNullableSchema(nil) {
		t.Fatalf("expected nil schema not nullable")
	}
	if !isNullableSchema(&openapi.Schema{Nullable: true, Type: "string"}) {
		t.Fatalf("expected Nullable=true schema to be nullable")
	}

	rawSpec := `{
  "openapi": "3.1.0",
  "info": { "title": "SchemaUnit", "version": "1.0.0" },
  "paths": {},
  "components": {
    "schemas": {
      "FileBlob": { "type": "string", "format": "binary" },
      "CatEvent": {
        "type": "object",
        "properties": {
          "kind": { "type": "integer", "const": 1 },
          "meow": { "type": "string" }
        }
      },
      "DogEvent": {
        "type": "object",
        "properties": {
          "kind": { "type": "integer" },
          "bark": { "type": "string" }
        }
      },
      "FallbackEvent": {
        "type": "object",
        "properties": { "raw": { "type": "string" } }
      },
      "StatusEnum": { "type": "string", "enum": ["open", "closed"] },
      "AnyTrue": true,
      "NeverFalse": false,
      "NullString": { "oneOf": [{ "type": "string" }, { "type": "null" }] },
      "DiscUnion": {
        "oneOf": [
          { "$ref": "#/components/schemas/CatEvent" },
          { "$ref": "#/components/schemas/FileBlob" },
          { "type": "string", "format": "byte" },
          { "type": "array", "items": { "type": "string" } }
        ],
        "discriminator": {
          "propertyName": "kind",
          "mapping": { "cat": "#/components/schemas/CatEvent" },
          "defaultMapping": "#/components/schemas/FallbackEvent"
        }
      },
      "OverlapUnion": {
        "anyOf": [
          { "$ref": "#/components/schemas/CatEvent" },
          { "$ref": "#/components/schemas/DogEvent" }
        ]
      },
      "PrimTriUnion": {
        "oneOf": [
          { "type": "string" },
          { "type": "integer" },
          { "type": "boolean" }
        ]
      },
      "ObjMapTrue": { "type": "object", "additionalProperties": true },
      "ObjMapInt": { "type": "object", "additionalProperties": { "type": "integer" } },
      "UntypedMapTrue": { "additionalProperties": true },
      "UntypedMapStr": { "additionalProperties": { "type": "string" } }
    }
  }
}`

	doc, err := openapi.ParseAndUpgrade([]byte(rawSpec), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade failed: %v", err)
	}
	doc.Components.Schemas["FileBlob"].XKind = "file"

	em := &emitter{
		doc:          doc,
		usedNames:    map[string]bool{"PayloadUnion": true},
		inlineByKey:  make(map[string]*inlineUnionView),
		reqValueRefs: make(map[string]map[string]bool),
	}

	sc := doc.Components.Schemas

	// Inline unions: discriminator + defaultMapping + file/bytes/slice branches + cache hit
	u1 := em.valueGoType("event", sc["DiscUnion"])
	u2 := em.valueGoType("eventAgain", sc["DiscUnion"])
	if u1 == "" || u1 != u2 {
		t.Fatalf("expected cached inline union name, got %q vs %q", u1, u2)
	}

	// Overlap union + collision on PayloadUnion -> PayloadUnion2
	if got := em.valueGoType("payload", sc["OverlapUnion"]); got != "PayloadUnion2" {
		t.Fatalf("expected PayloadUnion2 on collision, got %q", got)
	}

	// 3-branch primitive union & 1-part fallback in pickInlineUnionName
	if got := em.valueGoType("tri", sc["PrimTriUnion"]); got != "StringOrInt64Union" {
		t.Fatalf("expected StringOrInt64Union, got %q", got)
	}
	if got := em.pickInlineUnionName("", false, []string{"Only"}); got != "OnlyUnion" {
		t.Fatalf("expected OnlyUnion, got %q", got)
	}

	// detectIntConstUnion: nil guards, first-loop match, second-loop match, no-match
	if em.detectIntConstUnion([]string{"CatEvent"}) != nil {
		t.Fatalf("expected nil for single variant")
	}
	if em.detectIntConstUnion([]string{"CatEvent", "Missing"}) != nil {
		t.Fatalf("expected nil for missing schema")
	}
	if cu := em.detectIntConstUnion([]string{"CatEvent", "DogEvent"}); cu == nil || cu.MatchedVariant != "CatEvent" || cu.ConstValue != 1 {
		t.Fatalf("unexpected first-loop const union: %+v", cu)
	}
	if cu := em.detectIntConstUnion([]string{"DogEvent", "CatEvent"}); cu == nil || cu.MatchedVariant != "CatEvent" || cu.OtherVariant != "DogEvent" {
		t.Fatalf("unexpected second-loop const union: %+v", cu)
	}
	if em.detectIntConstUnion([]string{"DogEvent", "FallbackEvent"}) != nil {
		t.Fatalf("expected nil when neither variant has int const")
	}

	// valueGoType & responseGoType scalar, boolean, nullable, date, enum, and map branches
	if got := em.valueGoType("", nil); got != "json.RawMessage" {
		t.Fatalf("expected json.RawMessage for nil, got %q", got)
	}
	if got := em.valueGoType("", sc["AnyTrue"]); got != "json.RawMessage" {
		t.Fatalf("expected json.RawMessage for true schema, got %q", got)
	}
	if got := em.valueGoType("", sc["NeverFalse"]); got != "json.RawMessage" {
		t.Fatalf("expected json.RawMessage for false schema, got %q", got)
	}
	if got := em.valueGoType("", sc["NullString"]); got != "string" {
		t.Fatalf("expected string for single-branch nullable union, got %q", got)
	}
	if got := em.valueGoType("", &openapi.Schema{Ref: "#/components/schemas/FileBlob"}); got != "InputFile" {
		t.Fatalf("expected InputFile for file ref, got %q", got)
	}
	if got := em.valueGoType("", &openapi.Schema{Type: "string", XKind: "file"}); got != "InputFile" {
		t.Fatalf("expected InputFile for inline file schema, got %q", got)
	}
	if got := em.valueGoType("", &openapi.Schema{Type: "string", Format: "date"}); got == "" {
		t.Fatalf("expected allocated date type")
	}
	if got := em.valueGoType("", &openapi.Schema{Type: "string", Format: "uuid"}); got != "string" || !em.usesUUID {
		t.Fatalf("expected uuid string with usesUUID=true, got %q", got)
	}
	if got := em.valueGoType("m", sc["ObjMapTrue"]); got != "map[string]json.RawMessage" {
		t.Fatalf("unexpected ObjMapTrue type: %q", got)
	}
	if got := em.valueGoType("m", sc["ObjMapInt"]); got != "map[string]int64" {
		t.Fatalf("unexpected ObjMapInt type: %q", got)
	}
	if got := em.valueGoType("m", sc["UntypedMapTrue"]); got != "map[string]json.RawMessage" {
		t.Fatalf("unexpected UntypedMapTrue type: %q", got)
	}
	if got := em.valueGoType("m", sc["UntypedMapStr"]); got != "map[string]string" {
		t.Fatalf("unexpected UntypedMapStr type: %q", got)
	}

	if got, ptr := em.responseGoType(nil); got != "bool" || ptr {
		t.Fatalf("unexpected responseGoType(nil): %q, %v", got, ptr)
	}
	if got, ptr := em.responseGoType(sc["NullString"]); got != "*string" || ptr {
		t.Fatalf("unexpected responseGoType(NullString): %q, %v", got, ptr)
	}
	if got, ptr := em.responseGoType(&openapi.Schema{Type: "string", Format: "date"}); got == "" || ptr {
		t.Fatalf("unexpected responseGoType(date): %q, %v", got, ptr)
	}
	if got, ptr := em.responseGoType(&openapi.Schema{Ref: "#/components/schemas/StatusEnum"}); got != "StatusEnum" || ptr {
		t.Fatalf("unexpected responseGoType(StatusEnum): %q, %v", got, ptr)
	}
}
