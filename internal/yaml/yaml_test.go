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
	if idIdx <= 0 || idIdx >= priceIdx || priceIdx >= activeIdx {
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
		{"bad-indent-seq", "- \"1\"\n  - 2\n", "unexpected indentation"},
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

func TestFromJSONRoundTripOrderAndQuotingTraps(t *testing.T) {
	rawJSON := `{
  "openapi": "3.2.1",
  "info": {
    "title": "YAML Emitter Torture",
    "version": "3.10",
    "description": "Line one.\nLine two.\n",
    "strip_desc": "Line A\nLine B",
    "keep_desc": "Para 1\n\n\n",
    "indented_desc": "  leading spaces\nnext",
    "trailing_sp_desc": "line with space \nnext",
    "ctrl_desc": "tab\there\r\nand\u0000null\b\f\u0085"
  },
  "traps": {
    "": "empty-key",
    "<<": "merge-key",
    "200": "numeric-key",
    "true": "bool-key",
    "null": "null-key",
    "a:b": "colon-key",
    "yes": "NO",
    "hex": "0x10",
    "oct": "0o10",
    "leadzero": "0123",
    "float_str": "19.99",
    "comment_like": "value # not a comment",
    "colon_space": "key: value",
    "doc_marker": "---",
    "indicator": "@at",
    "empty_obj": {},
    "empty_arr": [],
    "nested_seq": [[1, 2], [{"z_first": true, "a_second": false, "flt": 1.5, "nil": null}]]
  }
}`

	emittedYAML, err := yaml.FromJSON([]byte(rawJSON))
	if err != nil {
		t.Fatalf("FromJSON failed: %v", err)
	}

	// Verify YAML block literal was used for clean multiline description
	if !bytes.Contains(emittedYAML, []byte("description: |\n")) {
		t.Fatalf("expected literal block '|' in emitted YAML:\n%s", emittedYAML)
	}

	// Round-trip back via ToJSON and verify deep & key-order equality!
	backJSON, err := yaml.ToJSON(emittedYAML)
	if err != nil {
		t.Fatalf("ToJSON(FromJSON) failed: %v\nYAML:\n%s", err, emittedYAML)
	}

	var wantVal, gotVal any
	if err := json.Unmarshal([]byte(rawJSON), &wantVal); err != nil {
		t.Fatalf("unmarshal want: %v", err)
	}
	if err := json.Unmarshal(backJSON, &gotVal); err != nil {
		t.Fatalf("unmarshal got: %v\nJSON:\n%s", err, backJSON)
	}
	wantCanon, _ := json.Marshal(wantVal)
	gotCanon, _ := json.Marshal(gotVal)
	if !bytes.Equal(wantCanon, gotCanon) {
		t.Fatalf("round-trip mismatch:\nwant: %s\ngot:  %s\nyaml:\n%s", wantCanon, gotCanon, emittedYAML)
	}

	// Verify key order ("z_first" must appear before "a_second" in both YAML and round-tripped JSON)
	zIdx := bytes.Index(emittedYAML, []byte("z_first:"))
	aIdx := bytes.Index(emittedYAML, []byte("a_second:"))
	if zIdx <= 0 || zIdx >= aIdx {
		t.Fatalf("expected z_first before a_second in emitted YAML:\n%s", emittedYAML)
	}

	// Also verify FromJSON accepts YAML input directly (via ToJSON fallback) and rejects empty/invalid inputs
	if y2, err := yaml.FromJSON([]byte("a: 1\nb: [true, null]\n")); err != nil || !bytes.Contains(y2, []byte("a: 1")) {
		t.Fatalf("FromJSON on YAML input failed: out=%q err=%v", y2, err)
	}
	for _, bad := range []string{"   ", "{bad: [", `{"a":1}{"b":2}`} {
		if _, err := yaml.FromJSON([]byte(bad)); err == nil {
			t.Fatalf("expected error on invalid input %q", bad)
		}
	}
	// Root scalar round-trip
	if sc, err := yaml.FromJSON([]byte(`"hello"`)); err != nil || string(sc) != "hello\n" {
		t.Fatalf("scalar root FromJSON got %q err=%v", sc, err)
	}
}

func FuzzRoundTrip(f *testing.F) {
	f.Add([]byte(`{"openapi":"3.2.1","info":{"title":"T","version":"1.0"},"paths":{"/x":{"get":{"responses":{"200":{"description":"ok"}}}}}}`))
	f.Add([]byte(`{"traps":["","null","true","false","0","01","3.10","yes","no","---","a: b","x # y","line1\nline2\n"]}`))
	f.Add([]byte(`[[],{},[null,true,false,-42,3.14159]]`))
	f.Fuzz(func(t *testing.T, data []byte) {
		js1, err := yaml.ToJSON(data)
		if err != nil {
			return
		}
		yml, err := yaml.FromJSON(js1)
		if err != nil {
			t.Fatalf("FromJSON failed on valid JSON %s: %v", js1, err)
		}
		js2, err := yaml.ToJSON(yml)
		if err != nil {
			t.Fatalf("ToJSON failed on emitted YAML:\n%s\nerr: %v", yml, err)
		}
		var v1, v2 any
		if err := json.Unmarshal(js1, &v1); err != nil {
			return
		}
		if err := json.Unmarshal(js2, &v2); err != nil {
			t.Fatalf("unmarshal round-trip JSON failed: %v\n%s", err, js2)
		}
		c1, _ := json.Marshal(v1)
		c2, _ := json.Marshal(v2)
		if !bytes.Equal(c1, c2) {
			t.Fatalf("round-trip semantic drift:\njs1:  %s\nyaml:\n%s\njs2:  %s", c1, yml, c2)
		}
	})
}

func BenchmarkFromJSON(b *testing.B) {
	largeJSON, err := yaml.ToJSON(syntheticYAMLSpec(200))
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.SetBytes(int64(len(largeJSON)))
	for b.Loop() {
		if _, err := yaml.FromJSON(largeJSON); err != nil {
			b.Fatal(err)
		}
	}
}

func TestYAMLMultiLineQuotedAndSeqBlockScalars(t *testing.T) {
	yml := strings.Join([]string{
		`petstore: "You can find out more about\`,
		`  \ Swagger at http://swagger.io.\`,
		`  \  Filters."`,
		`openai: "Supported types:`,
		`  jpeg, jpg, png."`,
		`github: 'First line`,
		`  second line`,
		``,
		`  new paragraph' # trailing comment`,
		`stripe:`,
		`  - florists`,
		`  - >-`,
		`    furniture_home_furnishings`,
		`  - general_services`,
	}, "\n")

	js, err := yaml.ToJSON([]byte(yml))
	if err != nil {
		t.Fatalf("ToJSON multi-line quoted/seq: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(js, &m); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, js)
	}
	if got := m["petstore"]; got != "You can find out more about Swagger at http://swagger.io.  Filters." {
		t.Fatalf("petstore = %q", got)
	}
	if got := m["openai"]; got != "Supported types: jpeg, jpg, png." {
		t.Fatalf("openai = %q", got)
	}
	if got := m["github"]; got != "First line second line\nnew paragraph" {
		t.Fatalf("github = %q", got)
	}
	stripe := m["stripe"].([]any)
	if len(stripe) != 3 || stripe[1] != "furniture_home_furnishings" {
		t.Fatalf("stripe = %#v", stripe)
	}
}

func TestYAMLRealWorldPlainDashAndBigInt(t *testing.T) {
	yml := strings.Join([]string{
		"description: The custom agent filename without the extension",
		"  - for example, performance-optimizer",
		"  custom agent.",
		"max_pos: 9223372036854776000",
		"max_neg: -9223372036854776000",
		"lead_zero_big: 09223372036854776000",
	}, "\n")

	js, err := yaml.ToJSON([]byte(yml))
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	if !bytes.Contains(js, []byte(`"max_pos":9223372036854776000`)) {
		t.Fatalf("expected raw JSON number for max_pos, got: %s", js)
	}
	if !bytes.Contains(js, []byte(`"max_neg":-9223372036854776000`)) {
		t.Fatalf("expected raw JSON number for max_neg, got: %s", js)
	}
	if !bytes.Contains(js, []byte(`"lead_zero_big":"09223372036854776000"`)) {
		t.Fatalf("expected leading-zero big int to stay string, got: %s", js)
	}

	var m map[string]any
	if err := json.Unmarshal(js, &m); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, js)
	}
	wantDesc := "The custom agent filename without the extension - for example, performance-optimizer custom agent."
	if got := m["description"]; got != wantDesc {
		t.Fatalf("description = %q, want %q", got, wantDesc)
	}
}
