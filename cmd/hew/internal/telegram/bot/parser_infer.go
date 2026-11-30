package bot

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func parseTypeExpr(expr, desc string, typeNames map[string]string) (*openapi.Schema, error) {
	s := strings.TrimSpace(expr)
	if rest, ok := cutPrefixFold(s, "Array of "); ok {
		items, err := parseTypeExpr(rest, desc, typeNames)
		if err != nil {
			return nil, err
		}
		return &openapi.Schema{Type: "array", Items: items}, nil
	}

	parts := splitUnionTokens(s)
	if len(parts) > 1 {
		var oneOf []*openapi.Schema
		seen := make(map[string]bool)
		for _, p := range parts {
			sub, err := parseTypeExpr(p, desc, typeNames)
			if err != nil {
				return nil, err
			}
			if len(sub.OneOf) > 0 {
				for _, leaf := range sub.OneOf {
					oneOf = appendUniqueBranch(oneOf, leaf, seen)
				}
			} else {
				oneOf = appendUniqueBranch(oneOf, sub, seen)
			}
		}
		if len(oneOf) == 1 {
			return oneOf[0], nil
		}
		return &openapi.Schema{OneOf: oneOf}, nil
	}

	if m := typeLinkRe.FindStringSubmatch(s); len(m) == 3 {
		target, ok := typeNames[m[2]]
		if !ok {
			return nil, fmt.Errorf("unresolved type slug %q in %q", m[2], expr)
		}
		return &openapi.Schema{Ref: "#/components/schemas/" + target}, nil
	}

	switch strings.ToLower(s) {
	case "integer", "int":
		return &openapi.Schema{Type: "integer", Format: "int64"}, nil
	case "float", "float number":
		return &openapi.Schema{Type: "number", Format: "double"}, nil
	case "boolean", "bool":
		return &openapi.Schema{Type: "boolean"}, nil
	case "true":
		return &openapi.Schema{Type: "boolean", Const: true}, nil
	case "string":
		if strings.Contains(desc, "attach://") && typeNames["inputfile"] != "" {
			return &openapi.Schema{
				OneOf: []*openapi.Schema{
					{Ref: "#/components/schemas/" + typeNames["inputfile"]},
					{Type: "string"},
				},
			}, nil
		}
		return &openapi.Schema{Type: "string"}, nil
	default:
		for _, canonical := range typeNames {
			if strings.EqualFold(canonical, s) {
				return &openapi.Schema{Ref: "#/components/schemas/" + canonical}, nil
			}
		}
		return nil, fmt.Errorf("unrecognized type expression %q", expr)
	}
}

func appendUniqueBranch(list []*openapi.Schema, branch *openapi.Schema, seen map[string]bool) []*openapi.Schema {
	key := branch.Ref + "|" + branch.Type + "|" + branch.Format
	if seen[key] {
		return list
	}
	seen[key] = true
	return append(list, branch)
}

func splitUnionTokens(s string) []string {
	normalized := strings.ReplaceAll(s, ", and ", " or ")
	normalized = strings.ReplaceAll(normalized, " and ", " or ")
	normalized = strings.ReplaceAll(normalized, ", ", " or ")
	raw := strings.Split(normalized, " or ")
	out := make([]string, 0, len(raw))
	for _, r := range raw {
		if t := strings.TrimSpace(r); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func extractReturnSchema(prose string, typeNames map[string]string) (*openapi.Schema, error) {
	var candidates []string
	for _, para := range strings.Split(prose, "\n") {
		p := strings.TrimSpace(para)
		if p == "" || strings.HasPrefix(p, "#") || strings.HasPrefix(p, ">") {
			continue
		}
		for _, sent := range strings.Split(p, ". ") {
			low := strings.ToLower(sent)
			if strings.Contains(low, "return") || strings.Contains(low, "on success") {
				candidates = append(candidates, sent)
			}
		}
	}
	clause := strings.Join(candidates, ". ")
	if clause == "" {
		clause = prose
	}
	low := strings.ToLower(clause)
	links := typeLinkRe.FindAllStringSubmatch(clause, -1)

	if len(links) >= 1 && strings.Contains(low, "otherwise") && strings.Contains(low, "true") {
		target := typeNames[links[0][2]]
		return &openapi.Schema{
			OneOf: []*openapi.Schema{
				{Ref: "#/components/schemas/" + target},
				{Type: "boolean"},
			},
		}, nil
	}

	if !strings.Contains(low, "otherwise") && boolReturnRe.MatchString(clause) {
		return &openapi.Schema{Type: "boolean"}, nil
	}

	isArray := strings.Contains(low, "array of ")
	if len(links) >= 1 {
		target, ok := typeNames[links[len(links)-1][2]]
		if ok {
			ref := &openapi.Schema{Ref: "#/components/schemas/" + target}
			if isArray {
				return &openapi.Schema{Type: "array", Items: ref}, nil
			}
			return ref, nil
		}
	}

	if intReturnRe.MatchString(clause) {
		s := &openapi.Schema{Type: "integer", Format: "int64"}
		if isArray {
			return &openapi.Schema{Type: "array", Items: s}, nil
		}
		return s, nil
	}
	if strReturnRe.MatchString(clause) {
		s := &openapi.Schema{Type: "string"}
		if isArray {
			return &openapi.Schema{Type: "array", Items: s}, nil
		}
		return s, nil
	}
	return &openapi.Schema{Type: "boolean"}, nil
}

func inferDiscriminators(doc *openapi.Document, rawDescs map[string]map[string]string) {
	schemas := doc.Components.Schemas
	candidates := []string{"type", "status", "source", "scope"}

	for name, s := range schemas {
		if s.Type != "object" {
			continue
		}
		for _, prop := range candidates {
			pSchema := s.Properties[prop]
			if pSchema == nil || pSchema.Type != "string" {
				continue
			}
			if m := constValueRe.FindStringSubmatch(rawDescs[name][prop]); len(m) == 2 {
				pSchema.Const = m[1]
			}
		}
		for prop, pSchema := range s.Properties {
			if pSchema.Type == "integer" {
				if m := intConstRe.FindStringSubmatch(strings.TrimSpace(rawDescs[name][prop])); len(m) == 2 {
					if v, err := strconv.ParseInt(m[1], 10, 64); err == nil {
						pSchema.Const = v
					}
				}
			}
		}
	}

	tryAttach := func(s *openapi.Schema) {
		for _, prop := range candidates {
			mapping := make(map[string]string, len(s.OneOf))
			refCount := 0
			allRefsMatched := true
			for _, v := range s.OneOf {
				if v.Ref == "" {
					continue
				}
				refCount++
				vName := strings.TrimPrefix(v.Ref, "#/components/schemas/")
				vSchema := schemas[vName]
				if vSchema == nil || vSchema.Properties[prop] == nil {
					allRefsMatched = false
					break
				}
				val, ok := vSchema.Properties[prop].Const.(string)
				if !ok || val == "" {
					allRefsMatched = false
					break
				}
				mapping[val] = v.Ref
			}
			if refCount >= 2 && allRefsMatched && len(mapping) == refCount {
				s.Discriminator = &openapi.Discriminator{
					PropertyName: prop,
					Mapping:      mapping,
				}
				return
			}
		}
	}

	var walk func(s *openapi.Schema)
	walk = func(s *openapi.Schema) {
		if s == nil {
			return
		}
		if len(s.OneOf) > 0 && s.Discriminator == nil {
			tryAttach(s)
		}
		walk(s.Items)
		for _, sub := range s.OneOf {
			walk(sub)
		}
		for _, prop := range s.Properties {
			walk(prop)
		}
	}

	for _, s := range schemas {
		walk(s)
	}
	for _, p := range doc.Paths {
		if p.Post != nil {
			if p.Post.RequestBody != nil {
				for _, mt := range p.Post.RequestBody.Content {
					walk(mt.Schema)
				}
			}
			for _, r := range p.Post.Responses {
				walk(r.XUnwrapped)
			}
		}
	}
}

func computeFileReachability(schemas map[string]*openapi.Schema) (direct map[string]bool, transitive map[string]bool) {
	direct = map[string]bool{"InputFile": true}
	transitive = map[string]bool{"InputFile": true}

	changed := true
	for changed {
		changed = false
		for name, s := range schemas {
			if transitive[name] {
				continue
			}
			if schemaRefsAny(s, transitive) {
				transitive[name] = true
				changed = true
			}
		}
	}
	return direct, transitive
}

func schemaRefsAny(s *openapi.Schema, targets map[string]bool) bool {
	if s == nil {
		return false
	}
	if s.Ref != "" {
		return targets[strings.TrimPrefix(s.Ref, "#/components/schemas/")]
	}
	if schemaRefsAny(s.Items, targets) {
		return true
	}
	for _, sub := range s.OneOf {
		if schemaRefsAny(sub, targets) {
			return true
		}
	}
	for _, prop := range s.Properties {
		if schemaRefsAny(prop, targets) {
			return true
		}
	}
	return false
}

func classifyParamFileMode(s *openapi.Schema, direct, transitive map[string]bool) string {
	if s == nil {
		return ""
	}
	if s.Ref != "" {
		name := strings.TrimPrefix(s.Ref, "#/components/schemas/")
		if direct[name] {
			return "direct"
		}
		if transitive[name] {
			return "attach"
		}
		return ""
	}
	if s.Items != nil && schemaRefsAny(s.Items, transitive) {
		return "attach"
	}
	hasDirect := false
	for _, sub := range s.OneOf {
		mode := classifyParamFileMode(sub, direct, transitive)
		if mode == "attach" {
			return "attach"
		}
		if mode == "direct" {
			hasDirect = true
		}
	}
	if hasDirect {
		return "direct"
	}
	return ""
}

func envelopeSchema(result *openapi.Schema) *openapi.Schema {
	return &openapi.Schema{
		Type:     "object",
		Required: []string{"ok"},
		Properties: map[string]*openapi.Schema{
			"ok":          {Type: "boolean"},
			"result":      result,
			"error_code":  {Type: "integer", Format: "int32"},
			"description": {Type: "string"},
		},
	}
}

func validateRefs(doc *openapi.Document) error {
	var missing []string
	var walk func(s *openapi.Schema)
	walk = func(s *openapi.Schema) {
		if s == nil {
			return
		}
		if s.Ref != "" {
			name := strings.TrimPrefix(s.Ref, "#/components/schemas/")
			if doc.Components.Schemas[name] == nil {
				missing = append(missing, name)
			}
		}
		walk(s.Items)
		for _, sub := range s.OneOf {
			walk(sub)
		}
		for _, prop := range s.Properties {
			walk(prop)
		}
	}
	for _, s := range doc.Components.Schemas {
		walk(s)
	}
	for _, p := range doc.Paths {
		if p.Post != nil {
			if p.Post.RequestBody != nil {
				for _, mt := range p.Post.RequestBody.Content {
					walk(mt.Schema)
				}
			}
			for _, r := range p.Post.Responses {
				walk(r.XUnwrapped)
			}
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("unresolved $ref schemas: %v", missing)
	}
	return nil
}
