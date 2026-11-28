package openapi

import (
	"bytes"
	"encoding/json"
	"strings"
)

type Document struct {
	OpenAPI      string                `json:"openapi"`
	Info         Info                  `json:"info"`
	Servers      []Server              `json:"servers,omitempty"`
	Paths        map[string]*PathItem  `json:"paths,omitempty"`
	Webhooks     map[string]*PathItem  `json:"webhooks,omitempty"`
	Components   *Components           `json:"components,omitempty"`
	XEnvelope    *Envelope             `json:"x-apic-envelope,omitempty"`
	XSourceSHA   string                `json:"x-apic-source-sha256,omitempty"`
	XReleaseDate string                `json:"x-apic-release-date,omitempty"`
	Security     []map[string][]string `json:"security,omitempty"`
}

// Envelope describes an RPC wrapper object around method responses (e.g., {"ok": true, "result": ...}).
type Envelope struct {
	OKField          string `json:"okField"`
	ResultField      string `json:"resultField"`
	ErrorCodeField   string `json:"errorCodeField,omitempty"`
	DescriptionField string `json:"descriptionField,omitempty"`
	ParametersField  string `json:"parametersField,omitempty"`
	ParametersSchema string `json:"parametersSchema,omitempty"`
}

type Info struct {
	Title       string `json:"title"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
}

type Server struct {
	URL         string                    `json:"url"`
	Description string                    `json:"description,omitempty"`
	Variables   map[string]ServerVariable `json:"variables,omitempty"`
}

type ServerVariable struct {
	Default     string `json:"default"`
	Description string `json:"description,omitempty"`
}

type MethodOp struct {
	Method string
	Op     *Operation
}

type PathItem struct {
	Parameters []Parameter `json:"parameters,omitempty"`
	Get        *Operation  `json:"get,omitempty"`
	Put        *Operation  `json:"put,omitempty"`
	Post       *Operation  `json:"post,omitempty"`
	Delete     *Operation  `json:"delete,omitempty"`
	Patch      *Operation  `json:"patch,omitempty"`
}

// Operations returns all non-nil HTTP operations on the PathItem in canonical order.
func (p *PathItem) Operations() []MethodOp {
	if p == nil {
		return nil
	}
	var out []MethodOp
	for _, m := range []MethodOp{
		{Method: "GET", Op: p.Get},
		{Method: "POST", Op: p.Post},
		{Method: "PUT", Op: p.Put},
		{Method: "PATCH", Op: p.Patch},
		{Method: "DELETE", Op: p.Delete},
	} {
		if m.Op != nil {
			out = append(out, m)
		}
	}
	return out
}

// EffectiveOperationID returns opID if non-empty, or synthesizes a deterministic ID from method + path.
func EffectiveOperationID(method, path, opID string) string {
	if opID != "" {
		return opID
	}
	var parts []string
	parts = append(parts, strings.ToLower(method))
	for _, seg := range strings.Split(strings.Trim(path, "/"), "/") {
		if seg == "" {
			continue
		}
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
			parts = append(parts, "by", strings.TrimSuffix(strings.TrimPrefix(seg, "{"), "}"))
		} else {
			parts = append(parts, seg)
		}
	}
	return strings.Join(parts, "_")
}

type Operation struct {
	OperationID string                 `json:"operationId"`
	Summary     string                 `json:"summary,omitempty"`
	Description string                 `json:"description,omitempty"`
	Parameters  []Parameter            `json:"parameters,omitempty"`
	RequestBody *RequestBody           `json:"requestBody,omitempty"`
	Responses   map[string]*Response   `json:"responses"`
	XMultipart  string                 `json:"x-apic-multipart,omitempty"` // "", "direct", or "attach"
	Security    *[]map[string][]string `json:"security,omitempty"`
}

type Parameter struct {
	Name        string  `json:"name"`
	In          string  `json:"in"`
	Required    bool    `json:"required,omitempty"`
	Description string  `json:"description,omitempty"`
	Schema      *Schema `json:"schema"`
}

type RequestBody struct {
	Required bool                  `json:"required,omitempty"`
	Content  map[string]*MediaType `json:"content"`
}

type Response struct {
	Description string                `json:"description"`
	Content     map[string]*MediaType `json:"content,omitempty"`
	XUnwrapped  *Schema               `json:"x-apic-result,omitempty"`
}

type MediaType struct {
	Schema     *Schema `json:"schema,omitempty"`
	ItemSchema *Schema `json:"itemSchema,omitempty"`
}

type Components struct {
	Schemas         map[string]*Schema         `json:"schemas,omitempty"`
	SecuritySchemes map[string]*SecurityScheme `json:"securitySchemes,omitempty"`
}

type SecurityScheme struct {
	Type         string `json:"type"`
	Description  string `json:"description,omitempty"`
	Name         string `json:"name,omitempty"`
	In           string `json:"in,omitempty"`
	Scheme       string `json:"scheme,omitempty"`
	BearerFormat string `json:"bearerFormat,omitempty"`
}

type Schema struct {
	BoolSchema           *bool              `json:"-"`
	Ref                  string             `json:"$ref,omitempty"`
	Type                 string             `json:"-"`
	Nullable             bool               `json:"-"`
	Format               string             `json:"format,omitempty"`
	Description          string             `json:"description,omitempty"`
	Enum                 []any              `json:"enum,omitempty"`
	Const                any                `json:"const,omitempty"`
	Items                *Schema            `json:"items,omitempty"`
	AdditionalProperties *Schema            `json:"additionalProperties,omitempty"`
	AllOf                []*Schema          `json:"allOf,omitempty"`
	OneOf                []*Schema          `json:"oneOf,omitempty"`
	AnyOf                []*Schema          `json:"anyOf,omitempty"`
	Discriminator        *Discriminator     `json:"discriminator,omitempty"`
	Properties           map[string]*Schema `json:"properties,omitempty"`
	PropertyOrder        []string           `json:"x-apic-property-order,omitempty"`
	Required             []string           `json:"required,omitempty"`
	XKind                string             `json:"x-apic-kind,omitempty"`
}

// IsFalse reports whether s represents the JSON Schema boolean literal `false`.
func (s *Schema) IsFalse() bool {
	return s != nil && s.BoolSchema != nil && !*s.BoolSchema
}

// IsTrue reports whether s represents the JSON Schema boolean literal `true`.
func (s *Schema) IsTrue() bool {
	return s != nil && s.BoolSchema != nil && *s.BoolSchema
}

// IsNullOnly reports whether s represents a standalone `{"type": "null"}` branch.
func (s *Schema) IsNullOnly() bool {
	return s != nil &&
		s.BoolSchema == nil &&
		s.Nullable &&
		s.Type == "" &&
		s.Ref == "" &&
		len(s.Properties) == 0 &&
		len(s.AllOf) == 0 &&
		len(s.OneOf) == 0 &&
		len(s.AnyOf) == 0 &&
		s.AdditionalProperties == nil &&
		len(s.Enum) == 0 &&
		s.Const == nil
}

func (s Schema) MarshalJSON() ([]byte, error) {
	if s.BoolSchema != nil {
		return json.Marshal(*s.BoolSchema)
	}
	type alias Schema
	var rawType any
	switch {
	case s.Type != "" && s.Nullable:
		rawType = []string{s.Type, "null"}
	case s.Type != "":
		rawType = s.Type
	case s.Nullable:
		rawType = "null"
	}
	return json.Marshal(struct {
		alias
		Type any `json:"type,omitempty"`
	}{
		alias: alias(s),
		Type:  rawType,
	})
}

func (s *Schema) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if bytes.Equal(trimmed, []byte("true")) {
		b := true
		*s = Schema{BoolSchema: &b}
		return nil
	}
	if bytes.Equal(trimmed, []byte("false")) {
		b := false
		*s = Schema{BoolSchema: &b}
		return nil
	}

	type alias Schema
	var aux struct {
		alias
		RawType json.RawMessage `json:"type"`
	}
	if err := json.Unmarshal(trimmed, &aux); err != nil {
		return err
	}
	*s = Schema(aux.alias)

	rawT := bytes.TrimSpace(aux.RawType)
	if len(rawT) == 0 || bytes.Equal(rawT, []byte("null")) {
		return nil
	}
	if rawT[0] == '"' {
		var str string
		if err := json.Unmarshal(rawT, &str); err != nil {
			return err
		}
		if str == "null" {
			s.Nullable = true
		} else {
			s.Type = str
		}
		return nil
	}
	if rawT[0] == '[' {
		var list []string
		if err := json.Unmarshal(rawT, &list); err != nil {
			return err
		}
		for _, tok := range list {
			if tok == "null" {
				s.Nullable = true
			} else if s.Type == "" {
				s.Type = tok
			}
		}
	}
	return nil
}

type Discriminator struct {
	PropertyName string            `json:"propertyName"`
	Mapping      map[string]string `json:"mapping,omitempty"`
}
