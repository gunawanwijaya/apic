package yaml_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/yaml"
)

func TestYAMLToJSONOpenAPIFeatures(t *testing.T) {
	yml := "%YAML 1.2\n" +
		"---\n" +
		"# OpenAPI YAML test spec\n" +
		"openapi: 3.2.1\n" +
		"info:\n" +
		"  title: YAML Store\n" +
		"  version: '1.0.0'\n" +
		"  description: |\n" +
		"    Line one.\n" +
		"    Line two.\n" +
		"  summary: >-\n" +
		"    Folded summary\n" +
		"    across lines\n" +
		"x-anchors:\n" +
		"  base: &base_props\n" +
		"    id:\n" +
		"      type: string\n" +
		"      format: uuid\n" +
		"    country:\n" +
		"      type: string\n" +
		"      enum: [NO, yes, off, on]\n" +
		"paths:\n" +
		"  /items/{id}:\n" +
		"    get:\n" +
		"      operationId: getItem\n" +
		"      parameters:\n" +
		"      - name: id\n" +
		"        in: path\n" +
		"        required: true\n" +
		"        schema: { type: string }\n" +
		"      responses:\n" +
		"        200:\n" +
		"          description: OK\n" +
		"          content:\n" +
		"            application/json:\n" +
		"              schema:\n" +
		"                \x24ref: '#/components/schemas/Item'\n" +
		"components:\n" +
		"  schemas:\n" +
		"    Item:\n" +
		"      type: object\n" +
		"      required: [id, price, active]\n" +
		"      properties:\n" +
		"        <<: *base_props\n" +
		"        price:\n" +
		"          type: number\n" +
		"          default: 19.99\n" +
		"        active:\n" +
		"          type: boolean\n" +
		"          default: true\n" +
		"        note:\n" +
		"          type: [string, 'null']\n" +
		"          default: null\n" +
		"...\n"

	js, err := yaml.ToJSON([]byte(yml))
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	if !json.Valid(js) {
		t.Fatalf("invalid JSON emitted:\n%s", js)
	}

	var root map[string]any
	if err := json.Unmarshal(js, &root); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	info := root["info"].(map[string]any)
	if info["description"] != "Line one.\nLine two.\n" {
		t.Fatalf("literal block scalar got %q", info["description"])
	}
	if info["summary"] != "Folded summary across lines" {
		t.Fatalf("folded strip scalar got %q", info["summary"])
	}

	props := root["components"].(map[string]any)["schemas"].(map[string]any)["Item"].(map[string]any)["properties"].(map[string]any)
	enumVals := props["country"].(map[string]any)["enum"].([]any)
	for i, want := range []string{"NO", "yes", "off", "on"} {
		if got, ok := enumVals[i].(string); !ok || got != want {
			t.Fatalf("enum[%d] = %#v, want string %q", i, enumVals[i], want)
		}
	}

	resps := root["paths"].(map[string]any)["/items/{id}"].(map[string]any)["get"].(map[string]any)["responses"].(map[string]any)
	if resps["200"] == nil {
		t.Fatalf("expected string key '200' in responses, got %v", resps)
	}

	idIdx := bytes.Index(js, []byte(`"id":`))
	priceIdx := bytes.Index(js, []byte(`"price":`))
	activeIdx := bytes.Index(js, []byte(`"active":`))
	if !(idIdx > 0 && idIdx < priceIdx && priceIdx < activeIdx) {
		t.Fatalf("expected property order id < price < active in JSON:\n%s", js)
	}
}

func TestYAMLToJSONFastPathAndEdgeCases(t *testing.T) {
	jsonIn := append([]byte{0xef, 0xbb, 0xbf}, []byte(`{"a":1,"b":"ok"}`)...)
	out, err := yaml.ToJSON(jsonIn)
	if err != nil || string(out) != `{"a":1,"b":"ok"}` {
		t.Fatalf("JSON fast-path failed: out=%q err=%v", out, err)
	}

	yml := strings.Join([]string{
		"plain: hello",
		"  world",
		"dq: \"line1\\n\\t\\u0041\\\"\\\\\"",
		"sq: 'it''s fine'",
		"hex: 0x10",
		"oct: 0o10",
		"leadzero: 0123",
		"keep: |2+",
		"    indented",
		"",
		"a: &a { k1: 1, shared: fromA }",
		"b: &b { k2: 2, shared: fromB }",
		"merged:",
		"  <<: [*a, *b]",
		"  own: 3",
		"matrix:",
		"  - - 1",
		"    - 2",
		"flowMulti: [",
		"  1,",
		"  2,",
		"]",
	}, "\n")
	js, err := yaml.ToJSON([]byte(yml))
	if err != nil {
		t.Fatalf("ToJSON edge cases: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(js, &m); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, js)
	}
	if m["plain"] != "hello world" || m["dq"] != "line1\n\tA\"\\" || m["sq"] != "it's fine" {
		t.Fatalf("unexpected scalars: %#v", m)
	}
	if m["hex"] != float64(16) || m["oct"] != float64(8) || m["leadzero"] != "0123" {
		t.Fatalf("unexpected numbers: hex=%#v oct=%#v leadzero=%#v", m["hex"], m["oct"], m["leadzero"])
	}
	if m["keep"] != "  indented\n\n" {
		t.Fatalf("unexpected |2+ scalar: %q", m["keep"])
	}
	merged := m["merged"].(map[string]any)
	if merged["k1"] != float64(1) || merged["k2"] != float64(2) || merged["shared"] != "fromA" || merged["own"] != float64(3) {
		t.Fatalf("unexpected merged map: %#v", merged)
	}
}

func TestYAMLToJSONRejections(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantErr string
	}{
		{"empty", "   \n# just comment\n", "empty document"},
		{"tab-indent", "a:\n\tb: 1\n", "tabs are not allowed"},
		{"complex-key", "? [a, b]\n: 1\n", "complex mapping keys"},
		{"custom-tag", "a: !custom foo\n", "unsupported YAML tag"},
		{"multi-doc", "---\na: 1\n---\nb: 2\n", "multiple YAML documents"},
		{"undef-alias", "a: *missing\n", "undefined alias"},
		{"bad-merge", "a:\n  <<: 123\n", "merge key"},
		{"bad-escape", "a: \"\\q\"\n", "invalid escape"},
		{"unterm-dq", "a: \"hello\n", "unterminated double-quoted"},
		{"unterm-sq", "a: 'hello\n", "unterminated single-quoted"},
		{"unterm-flow", "a: [1, 2\n", "unterminated flow"},
		{"non-finite", "a: .inf\n", "non-finite float"},
		{"bad-block-hdr", "a: |x\n  hi\n", "invalid block scalar header"},
		{"bad-directive", "%TAG !e! tag:example.com,2000:\n---\na: 1\n", "unsupported YAML directive"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := yaml.ToJSON([]byte(tc.input))
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got err=%v, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestYAMLToJSONAdditionalCoverage(t *testing.T) {
	yml := strings.Join([]string{
		"---",
		"escapes: \"\\0\\a\\b\\v\\f\\r\\e\\/\\ \\x41\\U00000042\"",
		"negzero: -0.0",
		"posflt: +2.5e1",
		"bools: [true, false, ~, null]",
		"folded: >",
		"  para one",
		"  continues",
		"",
		"  para two",
		"    indented line",
		"  back",
		"quoted_keys:",
		"  \"k1\": 1",
		"  'k2': 2",
		"flow_map: { &fk a: 1, 2: true, 3.5: null, false: \"f\", null: \"n\", empty:, << : { extra: 9 } }",
		"flow_ref: *fk",
		"empty_seq_item:",
		"  -",
		"  - &item_anchor",
		"    sub: val",
		"  - *item_anchor",
	}, "\n")

	js, err := yaml.ToJSON([]byte(yml))
	if err != nil {
		t.Fatalf("ToJSON additional: %v", err)
	}
	if !json.Valid(js) {
		t.Fatalf("invalid JSON: %s", js)
	}
	var m map[string]any
	if err := json.Unmarshal(js, &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if m["posflt"] != float64(25) {
		t.Fatalf("posflt = %#v", m["posflt"])
	}
	fm := m["flow_map"].(map[string]any)
	if fm["extra"] != float64(9) || fm["2"] != true || fm["false"] != "f" {
		t.Fatalf("unexpected flow_map: %#v", fm)
	}
	// Multi-line root-level flow mapping with YAML-only syntax (unquoted keys + trailing comma)
	flowDoc := "{\n  a: 1,\n  b: [true, false,],\n}\n"
	flowJS, err := yaml.ToJSON([]byte(flowDoc))
	if err != nil || !json.Valid(flowJS) {
		t.Fatalf("multi-line root flow mapping failed: out=%q err=%v", flowJS, err)
	}

	moreErrs := []struct {
		name    string
		in      string
		wantErr string
	}{
		{"unterm-flow-map", "a: {k: 1\n", "unterminated flow mapping"},
		{"flow-missing-colon", "a: {k 1}\n", "expected ':'"},
		{"flow-nonscalar-key", "a: {[1]: 2}\n", "non-scalar mapping keys"},
		{"bad-indent-map", "a: 1\n  b: 2\n", "unexpected indentation"},
		{"bad-indent-seq", "- 1\n  - 2\n", "unexpected indentation"},
		{"dup-chomp", "a: |--\n  x\n", "duplicate chomping"},
		{"dup-indent", "a: |23\n  x\n", "duplicate indentation"},
		{"bad-hex", "a: \"\\uZZZZ\"\n", "invalid unicode escape"},
		{"trunc-hex", "a: \"\\u00\"\n", "truncated hex escape"},
		{"empty-anchor", "a: &\n  b: 1\n", "empty anchor"},
		{"trailing-quoted", "a: \"hi\" extra\n", "unexpected trailing content"},
	}
	for _, tc := range moreErrs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := yaml.ToJSON([]byte(tc.in)); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got err=%v, want %q", err, tc.wantErr)
			}
		})
	}
}

func FuzzToJSON(f *testing.F) {
	f.Add([]byte("openapi: 3.2.1\ninfo:\n  title: Fuzz\n  version: '1.0'\npaths: {}\n"))
	f.Add([]byte("a: &x\n  k: [1, 2, {m: true}]\nb:\n  <<: *x\n  c: |-\n    hi\n"))
	f.Add([]byte(`{"openapi":"3.1.0","info":{"title":"JSON","version":"1.0"}}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		out, err := yaml.ToJSON(data)
		if err != nil {
			return
		}
		if !json.Valid(out) {
			t.Fatalf("ToJSON returned nil error but invalid JSON:\ninput:\n%s\noutput:\n%s", data, out)
		}
	})
}

func syntheticYAMLSpec(numOps int) []byte {
	var b bytes.Buffer
	b.WriteString("openapi: 3.2.1\ninfo:\n  title: BenchYAML\n  version: '1.0.0'\npaths:\n")
	numEntities := max(numOps/5, 4)
	for i := range numOps {
		ent := fmt.Sprintf("Entity%d", i%numEntities)
		fmt.Fprintf(&b, "  /v1/items/%d/{id}:\n", i)
		fmt.Fprintf(&b, "    get:\n")
		fmt.Fprintf(&b, "      operationId: getItem%d\n", i)
		fmt.Fprintf(&b, "      parameters:\n")
		fmt.Fprintf(&b, "        - name: id\n")
		fmt.Fprintf(&b, "          in: path\n")
		fmt.Fprintf(&b, "          required: true\n")
		fmt.Fprintf(&b, "          schema: { type: string, format: uuid }\n")
		fmt.Fprintf(&b, "        - name: limit\n")
		fmt.Fprintf(&b, "          in: query\n")
		fmt.Fprintf(&b, "          schema: { type: integer, default: 20 }\n")
		fmt.Fprintf(&b, "      responses:\n")
		fmt.Fprintf(&b, "        200:\n")
		fmt.Fprintf(&b, "          description: OK\n")
		fmt.Fprintf(&b, "          content:\n")
		fmt.Fprintf(&b, "            application/json:\n")
		fmt.Fprintf(&b, "              schema:\n")
		fmt.Fprintf(&b, "                \x24ref: '#/components/schemas/%s'\n", ent)
	}
	b.WriteString("components:\n  schemas:\n")
	for i := range numEntities {
		fmt.Fprintf(&b, "    Entity%d:\n", i)
		fmt.Fprintf(&b, "      type: object\n")
		fmt.Fprintf(&b, "      required: [id, name]\n")
		fmt.Fprintf(&b, "      properties:\n")
		fmt.Fprintf(&b, "        id: { type: string, format: uuid }\n")
		fmt.Fprintf(&b, "        name: { type: string }\n")
		fmt.Fprintf(&b, "        active: { type: boolean, default: true }\n")
		fmt.Fprintf(&b, "        due_date: { type: string, format: date }\n")
	}
	return b.Bytes()
}

func BenchmarkToJSON(b *testing.B) {
	smallYAML := syntheticYAMLSpec(10)
	medYAML := syntheticYAMLSpec(50)
	largeYAML := syntheticYAMLSpec(200)
	largeJSON, err := yaml.ToJSON(largeYAML)
	if err != nil {
		b.Fatal(err)
	}

	cases := []struct {
		name string
		data []byte
	}{
		{"JSONFastPath200Ops", largeJSON},
		{"YAMLSmall10Ops", smallYAML},
		{"YAMLMedium50Ops", medYAML},
		{"YAMLLarge200Ops", largeYAML},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.data)))
			for b.Loop() {
				if _, err := yaml.ToJSON(tc.data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
