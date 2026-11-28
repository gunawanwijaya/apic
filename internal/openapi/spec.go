package openapi

import (
	"bytes"
	"encoding/json"
	"sort"
	"strings"
)

const (
	Version32 = "3.2.1"
	Version31 = "3.1.1"
)

type Document struct {
	OpenAPI      string                `json:"openapi"`
	Self         string                `json:"$self,omitempty"`
	Info         Info                  `json:"info"`
	Tags         []Tag                 `json:"tags,omitempty"`
	Servers      []Server              `json:"servers,omitempty"`
	Paths        map[string]*PathItem  `json:"paths,omitempty"`
	Webhooks     map[string]*PathItem  `json:"webhooks,omitempty"`
	Components   *Components           `json:"components,omitempty"`
	Defs         map[string]*Schema    `json:"$defs,omitempty"`
	XEnvelope    *Envelope             `json:"x-apic-envelope,omitempty"`
	XSourceSHA   string                `json:"x-apic-source-sha256,omitempty"`
	XReleaseDate string                `json:"x-apic-release-date,omitempty"`
	Security     []map[string][]string `json:"security,omitempty"`
}

// Tag represents an OpenAPI 3.2 tag with optional hierarchical metadata.
type Tag struct {
	Name        string `json:"name"`
	Summary     string `json:"summary,omitempty"`
	Description string `json:"description,omitempty"`
	Parent      string `json:"parent,omitempty"`
	Kind        string `json:"kind,omitempty"`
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
	Summary     string `json:"summary,omitempty"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
}

type Server struct {
	Name        string                    `json:"name,omitempty"`
	URL         string                    `json:"url"`
	Description string                    `json:"description,omitempty"`
	Variables   map[string]ServerVariable `json:"variables,omitempty"`
}

type ServerVariable struct {
	Default     string   `json:"default"`
	Enum        []string `json:"enum,omitempty"`
	Description string   `json:"description,omitempty"`
}

type MethodOp struct {
	Method string
	Op     *Operation
}

type PathItem struct {
	Ref                  string                `json:"$ref,omitempty"`
	Summary              string                `json:"summary,omitempty"`
	Description          string                `json:"description,omitempty"`
	Parameters           []Parameter           `json:"parameters,omitempty"`
	Get                  *Operation            `json:"get,omitempty"`
	Put                  *Operation            `json:"put,omitempty"`
	Post                 *Operation            `json:"post,omitempty"`
	Delete               *Operation            `json:"delete,omitempty"`
	Patch                *Operation            `json:"patch,omitempty"`
	Query                *Operation            `json:"query,omitempty"`
	AdditionalOperations map[string]*Operation `json:"additionalOperations,omitempty"`
}

// Operations returns all non-nil HTTP operations on the PathItem in deterministic order.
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
		{Method: "QUERY", Op: p.Query},
	} {
		if m.Op != nil {
			out = append(out, m)
		}
	}
	if len(p.AdditionalOperations) > 0 {
		extra := make([]string, 0, len(p.AdditionalOperations))
		for verb, op := range p.AdditionalOperations {
			if op != nil && strings.TrimSpace(verb) != "" {
				extra = append(extra, verb)
			}
		}
		sort.Strings(extra)
		for _, verb := range extra {
			out = append(out, MethodOp{
				Method: strings.ToUpper(strings.TrimSpace(verb)),
				Op:     p.AdditionalOperations[verb],
			})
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
	Tags        []string               `json:"tags,omitempty"`
	Deprecated  bool                   `json:"deprecated,omitempty"`
	Parameters  []Parameter            `json:"parameters,omitempty"`
	RequestBody *RequestBody           `json:"requestBody,omitempty"`
	Responses   map[string]*Response   `json:"responses"`
	XMultipart  string                 `json:"x-apic-multipart,omitempty"` // "", "direct", or "attach"
	Security    *[]map[string][]string `json:"security,omitempty"`
}

type Parameter struct {
	Ref         string                `json:"$ref,omitempty"`
	Name        string                `json:"name,omitempty"`
	In          string                `json:"in,omitempty"` // "path", "query", "header", "cookie", "querystring"
	Required    bool                  `json:"required,omitempty"`
	Deprecated  bool                  `json:"deprecated,omitempty"`
	Style       string                `json:"style,omitempty"`
	Explode     *bool                 `json:"explode,omitempty"`
	Description string                `json:"description,omitempty"`
	Schema      *Schema               `json:"schema,omitempty"`
	Content     map[string]*MediaType `json:"content,omitempty"`
}

type Header struct {
	Ref         string                `json:"$ref,omitempty"`
	Description string                `json:"description,omitempty"`
	Required    bool                  `json:"required,omitempty"`
	Deprecated  bool                  `json:"deprecated,omitempty"`
	Style       string                `json:"style,omitempty"`
	Explode     *bool                 `json:"explode,omitempty"`
	Schema      *Schema               `json:"schema,omitempty"`
	Content     map[string]*MediaType `json:"content,omitempty"`
}

type RequestBody struct {
	Ref         string                `json:"$ref,omitempty"`
	Description string                `json:"description,omitempty"`
	Required    bool                  `json:"required,omitempty"`
	Content     map[string]*MediaType `json:"content,omitempty"`
}

type Response struct {
	Ref         string                `json:"$ref,omitempty"`
	Summary     string                `json:"summary,omitempty"`
	Description string                `json:"description,omitempty"`
	Headers     map[string]*Header    `json:"headers,omitempty"`
	Content     map[string]*MediaType `json:"content,omitempty"`
	XUnwrapped  *Schema               `json:"x-apic-result,omitempty"`
}

type MediaType struct {
	Ref        string  `json:"$ref,omitempty"`
	Schema     *Schema `json:"schema,omitempty"`
	ItemSchema *Schema `json:"itemSchema,omitempty"`
}

type Components struct {
	Schemas         map[string]*Schema         `json:"schemas,omitempty"`
	Parameters      map[string]*Parameter      `json:"parameters,omitempty"`
	RequestBodies   map[string]*RequestBody    `json:"requestBodies,omitempty"`
	Responses       map[string]*Response       `json:"responses,omitempty"`
	Headers         map[string]*Header         `json:"headers,omitempty"`
	PathItems       map[string]*PathItem       `json:"pathItems,omitempty"`
	SecuritySchemes map[string]*SecurityScheme `json:"securitySchemes,omitempty"`
	MediaTypes      map[string]*MediaType      `json:"mediaTypes,omitempty"`
}

type SecurityScheme struct {
	Type              string `json:"type"`
	Description       string `json:"description,omitempty"`
	Name              string `json:"name,omitempty"`
	In                string `json:"in,omitempty"`
	Scheme            string `json:"scheme,omitempty"`
	BearerFormat      string `json:"bearerFormat,omitempty"`
	OpenIDConnectURL  string `json:"openIdConnectUrl,omitempty"`
	OAuth2MetadataURL string `json:"oauth2MetadataUrl,omitempty"`
	Deprecated        bool   `json:"deprecated,omitempty"`
}

type Schema struct {
	BoolSchema           *bool              `json:"-"`
	Ref                  string             `json:"$ref,omitempty"`
	Type                 string             `json:"-"`
	Nullable             bool               `json:"-"`
	Format               string             `json:"format,omitempty"`
	Description          string             `json:"description,omitempty"`
	Default              any                `json:"default,omitempty"`
	Enum                 []any              `json:"enum,omitempty"`
	Const                any                `json:"const,omitempty"`
	Examples             []any              `json:"examples,omitempty"`
	ExclusiveMinimum     *float64           `json:"exclusiveMinimum,omitempty"`
	ExclusiveMaximum     *float64           `json:"exclusiveMaximum,omitempty"`
	Minimum              *float64           `json:"minimum,omitempty"`
	Maximum              *float64           `json:"maximum,omitempty"`
	Items                *Schema            `json:"items,omitempty"`
	AdditionalProperties *Schema            `json:"additionalProperties,omitempty"`
	AllOf                []*Schema          `json:"allOf,omitempty"`
	OneOf                []*Schema          `json:"oneOf,omitempty"`
	AnyOf                []*Schema          `json:"anyOf,omitempty"`
	Discriminator        *Discriminator     `json:"discriminator,omitempty"`
	Defs                 map[string]*Schema `json:"$defs,omitempty"`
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
		RawType       json.RawMessage `json:"type"`
		RawProperties json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(trimmed, &aux); err != nil {
		return err
	}
	*s = Schema(aux.alias)

	rawProps := bytes.TrimSpace(aux.RawProperties)
	if len(rawProps) > 0 && !bytes.Equal(rawProps, []byte("null")) {
		if err := json.Unmarshal(rawProps, &s.Properties); err != nil {
			return err
		}
		if len(s.PropertyOrder) == 0 && len(s.Properties) > 0 {
			if order := extractJSONObjectKeyOrder(rawProps); len(order) > 0 {
				s.PropertyOrder = order
			}
		}
	}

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

// extractJSONObjectKeyOrder scans the top-level keys of a JSON object in exact declaration order.
func extractJSONObjectKeyOrder(raw json.RawMessage) []string {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return nil
	}
	var keys []string
	seen := make(map[string]bool)
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return keys
		}
		key, ok := kt.(string)
		if !ok {
			return keys
		}
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return keys
		}
		if !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	return keys
}

type Discriminator struct {
	PropertyName   string            `json:"propertyName"`
	Mapping        map[string]string `json:"mapping,omitempty"`
	DefaultMapping string            `json:"defaultMapping,omitempty"`
}
