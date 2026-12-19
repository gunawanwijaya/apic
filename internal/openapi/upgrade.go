package openapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gunawanwijaya/apic/internal/depgraph"
	"github.com/gunawanwijaya/apic/internal/wsdl"
	"github.com/gunawanwijaya/apic/internal/yaml"
)

// Resolver loads external $ref or import targets (local paths, relative paths, or URLs)
// without embedding filesystem, caching, or network I/O inside the compiler core.
type Resolver func(ctx context.Context, target string) ([]byte, error)

// UpgradeOptions configures target OpenAPI dialect emission and external $ref bundling.
type UpgradeOptions struct {
	// Target controls the output OpenAPI version ("", "3.2", "3.2.1" -> "3.2.1"; "3.1", "3.1.0", "3.1.1" -> "3.1.1").
	Target string
	// BaseRef is an optional logical root identifier (path or URL) used to resolve relative external $ref links.
	BaseRef string
	// Resolver loads all external $ref targets. Composite schemas fail closed when nil.
	Resolver Resolver
	// Partial enables opt-in partial compilation on missing external refs and
	// emits a failure-only dependency graph alongside the valid pruned spec.
	Partial bool
}

// UpgradeResult pairs canonical OpenAPI output bytes with an optional
// failure-only dependency graph when UpgradeOptions.Partial pruned broken refs.
type UpgradeResult struct {
	Spec  []byte
	Graph *depgraph.Report
}

// ParseStrict32 validates that raw is already an OpenAPI 3.2.x specification, bundles any
// external $ref documents, and resolves internal components.
func ParseStrict32(raw []byte, opts UpgradeOptions) (*Document, error) {
	jsonBytes, err := yaml.ToJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("decode spec: %w", err)
	}
	var hdr struct {
		Swagger string `json:"swagger"`
		OpenAPI string `json:"openapi"`
	}
	if err := json.Unmarshal(jsonBytes, &hdr); err != nil {
		return nil, fmt.Errorf("decode spec header: %w", err)
	}
	switch {
	case strings.TrimSpace(hdr.Swagger) != "":
		return nil, fmt.Errorf("input is Swagger %s; apic generate requires OpenAPI 3.2.x (run 'apic convert -to openapi@3.2' first)", strings.TrimSpace(hdr.Swagger))
	case strings.TrimSpace(hdr.OpenAPI) == "":
		return nil, fmt.Errorf("missing 'openapi' version field")
	case !strings.HasPrefix(strings.TrimSpace(hdr.OpenAPI), "3.2"):
		return nil, fmt.Errorf("input is OpenAPI %s; apic generate requires OpenAPI 3.2.x (run 'apic convert -to openapi@3.2' first)", strings.TrimSpace(hdr.OpenAPI))
	}
	opts.Target = "3.2"
	return ParseAndUpgrade(raw, opts)
}

// ParseAndUpgrade upgrades any Swagger 2.0 or OpenAPI 3.0.x/3.1.x/3.2.x JSON or YAML payload
// into a normalized, bundled, component-resolved OpenAPI Document.
func ParseAndUpgrade(raw []byte, opts UpgradeOptions) (*Document, error) {
	upgraded, err := UpgradeBytes(raw, opts)
	if err != nil {
		return nil, err
	}
	var doc Document
	if err := json.Unmarshal(upgraded, &doc); err != nil {
		return nil, err
	}
	if err := Resolve(&doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

// ClampTarget adjusts an already-compiled Document to match Target ("3.2" default or "3.1").
func ClampTarget(doc *Document, target string) error {
	if doc == nil {
		return nil
	}
	norm, err := normalizeTarget(target)
	if err != nil {
		return err
	}
	if norm == Version32 {
		doc.OpenAPI = Version32
		return nil
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	clamped, err := UpgradeBytes(raw, UpgradeOptions{Target: "3.1"})
	if err != nil {
		return err
	}
	var out Document
	if err := json.Unmarshal(clamped, &out); err != nil {
		return err
	}
	*doc = out
	return nil
}

// UpgradeBytes rewrites a raw JSON, YAML, WSDL 1.1, or XSD 1.0 specification
// into canonical OpenAPI 3.2.1 JSON (or 3.1.1 when opts.Target == "3.1").
func UpgradeBytes(raw []byte, opts UpgradeOptions) ([]byte, error) {
	res, err := UpgradeBytesWithReport(raw, opts)
	if err != nil {
		return nil, err
	}
	return res.Spec, nil
}

// UpgradeBytesWithReport rewrites a specification into canonical OpenAPI JSON
// and returns a failure-only dependency graph when opts.Partial prunes broken refs.
func UpgradeBytesWithReport(raw []byte, opts UpgradeOptions) (UpgradeResult, error) {
	targetVer, err := normalizeTarget(opts.Target)
	if err != nil {
		return UpgradeResult{}, err
	}

	var xmlGraph *depgraph.Report
	if wsdl.IsXML(raw) {
		var wRes wsdl.Resolver
		if opts.Resolver != nil {
			wRes = wsdl.Resolver(opts.Resolver)
		}
		wres, err := wsdl.ConvertToOpenAPIWithReport(raw, wsdl.Options{
			BaseRef:  opts.BaseRef,
			Resolver: wRes,
			Partial:  opts.Partial,
		})
		if err != nil {
			return UpgradeResult{}, err
		}
		if targetVer == Version32 {
			return UpgradeResult{Spec: wres.Spec, Graph: wres.Graph}, nil
		}
		raw = wres.Spec
		xmlGraph = wres.Graph
	}

	jsonBytes, err := yaml.ToJSON(raw)
	if err != nil {
		return UpgradeResult{}, fmt.Errorf("decode spec: %w", err)
	}

	rootAny, err := decodePreservingPropertyOrder(jsonBytes)
	if err != nil {
		return UpgradeResult{}, fmt.Errorf("decode spec JSON: %w", err)
	}
	root, ok := rootAny.(map[string]any)
	if !ok {
		return UpgradeResult{}, fmt.Errorf("spec root must be a JSON/YAML object")
	}

	gb, err := bundleExternalRefs(root, opts)
	if err != nil {
		return UpgradeResult{}, err
	}

	swagVer, _ := root["swagger"].(string)
	oasVer, _ := root["openapi"].(string)

	switch {
	case strings.HasPrefix(strings.TrimSpace(swagVer), "2."):
		upgradeSwagger2To30(root)
		upgrade30To32(root)
	case strings.HasPrefix(strings.TrimSpace(oasVer), "3.0"):
		upgrade30To32(root)
	case strings.HasPrefix(strings.TrimSpace(oasVer), "3.1"), strings.HasPrefix(strings.TrimSpace(oasVer), "3.2"):
		upgrade31To32(root)
	case swagVer == "" && oasVer == "":
		return UpgradeResult{}, fmt.Errorf("missing 'openapi' or 'swagger' version field")
	default:
		if swagVer != "" {
			return UpgradeResult{}, fmt.Errorf("unsupported swagger version %q", swagVer)
		}
		return UpgradeResult{}, fmt.Errorf("unsupported openapi version %q", oasVer)
	}

	graph := xmlGraph
	if opts.Partial && gb != nil && gb.HasMissing() {
		graph = pruneOpenAPIPartial(root, gb)
	}

	if targetVer == Version31 {
		clampMapTo31(root)
		root["openapi"] = Version31
	} else {
		root["openapi"] = Version32
	}

	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return UpgradeResult{}, err
	}
	return UpgradeResult{Spec: append(out, '\n'), Graph: graph}, nil
}

func decodePreservingPropertyOrder(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	val, _, err := decodeValueWithOrder(dec)
	if err != nil {
		return nil, err
	}
	return val, nil
}

func decodeValueWithOrder(dec *json.Decoder) (any, []string, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, nil, err
	}
	delim, isDelim := tok.(json.Delim)
	if !isDelim {
		return tok, nil, nil
	}
	switch delim {
	case '{':
		obj := make(map[string]any)
		var keys []string
		seen := make(map[string]bool)
		var propKeys []string
		for dec.More() {
			kt, err := dec.Token()
			if err != nil {
				return nil, nil, err
			}
			k := kt.(string)
			child, childKeys, err := decodeValueWithOrder(dec)
			if err != nil {
				return nil, nil, err
			}
			obj[k] = child
			if !seen[k] {
				seen[k] = true
				keys = append(keys, k)
			}
			if k == "properties" && len(childKeys) > 0 {
				if cm, ok := child.(map[string]any); ok && isLikelySchemaPropertiesMap(cm) {
					propKeys = childKeys
				}
			}
		}
		if _, err := dec.Token(); err != nil {
			return nil, nil, err
		}
		if len(propKeys) > 0 {
			if _, exists := obj["x-apic-property-order"]; !exists {
				orderAny := make([]any, len(propKeys))
				for i, pk := range propKeys {
					orderAny[i] = pk
				}
				obj["x-apic-property-order"] = orderAny
			}
		}
		return obj, keys, nil
	case '[':
		var arr []any
		for dec.More() {
			elem, _, err := decodeValueWithOrder(dec)
			if err != nil {
				return nil, nil, err
			}
			arr = append(arr, elem)
		}
		if _, err := dec.Token(); err != nil {
			return nil, nil, err
		}
		if arr == nil {
			arr = []any{}
		}
		return arr, nil, nil
	default:
		return nil, nil, fmt.Errorf("unexpected delimiter %v", delim)
	}
}

func isLikelySchemaPropertiesMap(m map[string]any) bool {
	for _, v := range m {
		switch v.(type) {
		case map[string]any, bool:
		default:
			return false
		}
	}
	return len(m) > 0
}

func normalizeTarget(t string) (string, error) {
	switch strings.TrimSpace(t) {
	case "", "3.2", "3.2.0", "3.2.1":
		return Version32, nil
	case "3.1", "3.1.0", "3.1.1":
		return Version31, nil
	default:
		return "", fmt.Errorf("unsupported target version %q (valid: 3.2, 3.1)", t)
	}
}

func ensureComponents(root map[string]any) map[string]any {
	if c, ok := root["components"].(map[string]any); ok && c != nil {
		return c
	}
	c := make(map[string]any)
	root["components"] = c
	return c
}

func toStringSlice(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, elem := range arr {
		if s, ok := elem.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

func slicesContainsFold(list []string, target string) bool {
	for _, item := range list {
		if strings.EqualFold(baseMedia(item), target) {
			return true
		}
	}
	return false
}
