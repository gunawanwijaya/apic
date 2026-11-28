package golang_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestMixedRecursiveUnionAndFastMarshalVariant(t *testing.T) {
	t.Parallel()
	doc := &openapi.Document{
		OpenAPI: "3.1.0",
		Info:    openapi.Info{Title: "RichDoc API", Version: "1.0.0"},
		Components: &openapi.Components{
			Schemas: map[string]*openapi.Schema{
				"Span": {
					OneOf: []*openapi.Schema{
						{Type: "string"},
						{Type: "array", Items: &openapi.Schema{Ref: "#/components/schemas/Span"}},
						{Ref: "#/components/schemas/SpanBold"},
						{Ref: "#/components/schemas/SpanItalic"},
					},
					Discriminator: &openapi.Discriminator{
						PropertyName: "type",
						Mapping: map[string]string{
							"bold":   "#/components/schemas/SpanBold",
							"italic": "#/components/schemas/SpanItalic",
						},
					},
				},
				"SpanBold": {
					Type:          "object",
					Required:      []string{"type", "text"},
					PropertyOrder: []string{"meta", "type", "text"},
					Properties: map[string]*openapi.Schema{
						"meta": {Ref: "#/components/schemas/MetaBox"},
						"type": {Type: "string", Const: "bold"},
						"text": {Ref: "#/components/schemas/Span"},
					},
				},
				"SpanItalic": {
					Type:     "object",
					Required: []string{"text"},
					Properties: map[string]*openapi.Schema{
						"type": {Type: "string", Const: "italic"},
						"text": {Ref: "#/components/schemas/Span"},
					},
				},
				"MetaBox": {
					Type:     "object",
					Required: []string{"type"},
					Properties: map[string]*openapi.Schema{
						"type": {Type: "string"},
					},
				},
			},
		},
	}

	code, err := golang.Generate(doc, golang.Options{
		Package:    "richdoc",
		Components: map[string]bool{"none": true},
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/richdoc\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "richdoc_gen.go"), code, 0o644)

	testSrc := `package richdoc_test

import (
	"encoding/json"
	"testing"

	"example.com/richdoc"
)

func TestMixedSpanRoundTrip(t *testing.T) {
	t.Parallel()
	// Nested MetaBox has {"type":""} BEFORE outer SpanBold's {"type":""},
	// and SpanItalic omits *string Type via omitzero — exercising all marshalVariant paths.
	tree := richdoc.Span{
		Value: richdoc.SpanSlice{
			{Value: richdoc.SpanString("Hello, ")},
			{Value: richdoc.SpanBold{
				Meta: &richdoc.MetaBox{Type: ""},
				Text: richdoc.Span{
					Value: richdoc.SpanItalic{
						Text: richdoc.Span{Value: richdoc.SpanString("world")},
					},
				},
			}},
		},
	}

	raw, err := json.Marshal(tree)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	want := ` + "`" + `["Hello, ",{"meta":{"type":""},"type":"bold","text":{"type":"italic","text":"world"}}]` + "`" + `
	if string(raw) != want {
		t.Fatalf("got  %s\nwant %s", raw, want)
	}

	var decoded richdoc.Span
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	items, ok := decoded.Value.(richdoc.SpanSlice)
	if !ok || len(items) != 2 {
		t.Fatalf("expected SpanSlice len 2, got %#v", decoded.Value)
	}
	if s, ok := items[0].Value.(richdoc.SpanString); !ok || s != "Hello, " {
		t.Fatalf("expected SpanString, got %#v", items[0].Value)
	}
	bold, ok := items[1].Value.(richdoc.SpanBold)
	if !ok || bold.Type != "bold" || bold.Meta.Type != "" {
		t.Fatalf("unexpected SpanBold: %+v", bold)
	}
	italic, ok := bold.Text.Value.(richdoc.SpanItalic)
	if !ok || italic.Text.Value != richdoc.SpanString("world") {
		t.Fatalf("unexpected SpanItalic: %+v", italic)
	}
}
`
	_ = os.WriteFile(filepath.Join(tmp, "richdoc_test.go"), []byte(testSrc), 0o644)
	cmd := exec.Command("go", "test", "-race", "./...")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("richdoc test failed: %v\n%s", err, string(out))
	}
}
