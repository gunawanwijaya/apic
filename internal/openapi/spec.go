package openapi

import "strings"

type Document struct {
	OpenAPI      string               `json:"openapi"`
	Info         Info                 `json:"info"`
	Servers      []Server             `json:"servers,omitempty"`
	Paths        map[string]*PathItem `json:"paths,omitempty"`
	Webhooks     map[string]*PathItem `json:"webhooks,omitempty"`
	Components   *Components          `json:"components,omitempty"`
	XEnvelope    *Envelope            `json:"x-apic-envelope,omitempty"`
	XSourceSHA   string               `json:"x-apic-source-sha256,omitempty"`
	XReleaseDate string               `json:"x-apic-release-date,omitempty"`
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
	OperationID string               `json:"operationId"`
	Summary     string               `json:"summary,omitempty"`
	Description string               `json:"description,omitempty"`
	Parameters  []Parameter          `json:"parameters,omitempty"`
	RequestBody *RequestBody         `json:"requestBody,omitempty"`
	Responses   map[string]*Response `json:"responses"`
	XMultipart  string               `json:"x-apic-multipart,omitempty"` // "", "direct", or "attach"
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
	Schema *Schema `json:"schema"`
}

type Components struct {
	Schemas map[string]*Schema `json:"schemas,omitempty"`
}

type Schema struct {
	Ref                  string             `json:"$ref,omitempty"`
	Type                 string             `json:"type,omitempty"`
	Format               string             `json:"format,omitempty"`
	Description          string             `json:"description,omitempty"`
	Const                any                `json:"const,omitempty"`
	Items                *Schema            `json:"items,omitempty"`
	Properties           map[string]*Schema `json:"properties,omitempty"`
	PropertyOrder        []string           `json:"x-apic-field-order,omitempty"`
	Required             []string           `json:"required,omitempty"`
	OneOf                []*Schema          `json:"oneOf,omitempty"`
	Discriminator        *Discriminator     `json:"discriminator,omitempty"`
	AdditionalProperties any                `json:"additionalProperties,omitempty"`
	XKind                string             `json:"x-apic-kind,omitempty"` // e.g., "file"
}

type Discriminator struct {
	PropertyName string            `json:"propertyName"`
	Mapping      map[string]string `json:"mapping,omitempty"`
}
