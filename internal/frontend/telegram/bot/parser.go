package bot

import (
	"fmt"
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

var (
	unionStringRe  = regexp.MustCompile(`(?i)\b(?:can be|either)\b[^.]*\ba String\b`)
	unionArrayRe   = regexp.MustCompile(`(?i)\b(?:can be|either)\b[^.]*\ban Array of ([A-Za-z0-9_]+)\b`)
	intConstRe     = regexp.MustCompile(`(?i)\balways\s+[*_]?(-?[0-9]+)[*_]?(?:[. ,;]|$)`)
	headingRe      = regexp.MustCompile(`(?m)^#\s+([A-Za-z0-9_]+)\s*$`)
	versionRe      = regexp.MustCompile(`Bot API\s+([0-9]+\.[0-9]+)`)
	releaseDateRe  = regexp.MustCompile(`(?m)^####\s+([A-Za-z]+\s+[0-9]{1,2},\s+[0-9]{4})\s*$`)
	tableDividerRe = regexp.MustCompile(`^[|][-:| ]+[|]$`)
	unionBulletRe  = regexp.MustCompile(`^\s*[-*]\s+\x5b[^\x5d]+\x5d\(/bots/api/types/([a-z0-9_]+)\.md\)`)
	typeLinkRe     = regexp.MustCompile(`\x5b([^\x5d]+)\x5d\(/bots/api/types/([a-z0-9_]+)\.md\)`)
	anyMdLinkRe    = regexp.MustCompile(`\x5b([^\x5d]+)\x5d\([^)]+\)`)
	constValueRe   = regexp.MustCompile(`(?:always|must be)\s+(?:["“*'` + "`" + `])([A-Za-z0-9_-]+)(?:["”*'` + "`" + `])`)
	boolReturnRe   = regexp.MustCompile(`(?i)\breturns?\s+\*?_?true\*?_?\b|\*?_?true\*?_?\s+is\s+returned\b`)
	intReturnRe    = regexp.MustCompile(`(?i)\breturns?\b[^.]*\b(?:int|integer|integers)\b|\b(?:int|integer|integers)\b[^.]*\bis\s+returned\b`)
	strReturnRe    = regexp.MustCompile(`(?i)\breturns?\b[^.]*\b(?:string|strings)\b|\b(?:string|strings)\b[^.]*\bis\s+returned\b`)
)

// Compile parses a sharded Telegram Bot API Markdown bundle into a validated OpenAPI 3.1.0 Document.
func Compile(b *Bundle) (*openapi.Document, error) {
	if len(b.Types) == 0 || len(b.Methods) == 0 {
		return nil, fmt.Errorf("incomplete bundle: %d types, %d methods", len(b.Types), len(b.Methods))
	}

	version := "0.0"
	if m := versionRe.FindStringSubmatch(b.Changelog); len(m) == 2 {
		version = m[1]
	}
	releaseDate := ""
	if m := releaseDateRe.FindStringSubmatch(b.Changelog); len(m) == 2 {
		releaseDate = m[1]
	}

	typeNames := make(map[string]string, len(b.Types))
	for slug, md := range b.Types {
		name := extractHeading(md)
		if name == "" {
			return nil, fmt.Errorf("type shard %q missing # Heading", slug)
		}
		typeNames[slug] = name
	}

	methodNames := make(map[string]string, len(b.Methods))
	for slug, md := range b.Methods {
		name := extractHeading(md)
		if name == "" {
			return nil, fmt.Errorf("method shard %q missing # Heading", slug)
		}
		methodNames[slug] = name
	}

	doc := &openapi.Document{
		OpenAPI: "3.1.0",
		Info: openapi.Info{
			Title:       "Telegram Bot API",
			Version:     version,
			Description: "Normalized OpenAPI 3.1.0 specification compiled from official Telegram Bot API Markdown.",
		},
		Servers: []openapi.Server{
			{
				URL: "https://api.telegram.org/bot{token}",
				Variables: map[string]openapi.ServerVariable{
					"token": {Default: "123456:ABC-DEF", Description: "Bot authentication token from @BotFather"},
				},
			},
		},
		Paths:      make(map[string]*openapi.PathItem, len(b.Methods)),
		Components: &openapi.Components{Schemas: make(map[string]*openapi.Schema, len(b.Types)+2)},
		XEnvelope: &openapi.Envelope{
			OKField:          "ok",
			ResultField:      "result",
			ErrorCodeField:   "error_code",
			DescriptionField: "description",
			ParametersField:  "parameters",
			ParametersSchema: "ResponseParameters",
		},
		XSourceSHA:   b.SHA256(),
		XReleaseDate: releaseDate,
	}

	rawDescByProp := make(map[string]map[string]string)
	for slug, md := range b.Types {
		name := typeNames[slug]
		schema, fieldDescs, err := parseTypeShard(name, md, typeNames)
		if err != nil {
			return nil, fmt.Errorf("parse type %s: %w", name, err)
		}
		doc.Components.Schemas[name] = schema
		if len(fieldDescs) > 0 {
			rawDescByProp[name] = fieldDescs
		}
	}

	directFile, transitiveFile := computeFileReachability(doc.Components.Schemas)

	for slug, md := range b.Methods {
		name := methodNames[slug]
		op, err := parseMethodShard(name, md, typeNames, directFile, transitiveFile)
		if err != nil {
			return nil, fmt.Errorf("parse method %s: %w", name, err)
		}
		doc.Paths["/"+name] = &openapi.PathItem{Post: op}
	}

	inferDiscriminators(doc, rawDescByProp)

	if _, ok := doc.Components.Schemas["Update"]; ok {
		doc.Webhooks = map[string]*openapi.PathItem{
			"update": {
				Post: &openapi.Operation{
					OperationID: "handleWebhookUpdate",
					Summary:     "Receive incoming Telegram Update via HTTPS webhook",
					Parameters: []openapi.Parameter{
						{
							Name:        "X-Telegram-Bot-Api-Secret-Token",
							In:          "header",
							Required:    false,
							Description: "Optional secret token configured via setWebhook",
							Schema:      &openapi.Schema{Type: "string"},
						},
					},
					RequestBody: &openapi.RequestBody{
						Required: true,
						Content: map[string]*openapi.MediaType{
							"application/json": {
								Schema: &openapi.Schema{Ref: "#/components/schemas/Update"},
							},
						},
					},
					Responses: map[string]*openapi.Response{
						"200": {Description: "Update acknowledged"},
					},
				},
			},
		}
	}

	if err := validateRefs(doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func extractHeading(md string) string {
	if m := headingRe.FindStringSubmatch(md); len(m) == 2 {
		return m[1]
	}
	return ""
}

func parseTypeShard(name, md string, typeNames map[string]string) (*openapi.Schema, map[string]string, error) {
	prose, rows := extractTableAndProse(md, 3, "Field")
	desc := cleanProse(prose)

	if name == "InputFile" {
		return &openapi.Schema{
			Type:        "string",
			Format:      "binary",
			Description: desc,
			XKind:       "file",
		}, nil, nil
	}

	if len(rows) > 0 {
		props := make(map[string]*openapi.Schema, len(rows))
		order := make([]string, 0, len(rows))
		var req []string
		rawDescs := make(map[string]string, len(rows))

		for _, r := range rows {
			fieldName := strings.TrimSpace(r[0])
			typeExpr := strings.TrimSpace(r[1])
			rawFieldDesc := strings.TrimSpace(r[2])
			rawDescs[fieldName] = rawFieldDesc

			optional := strings.HasPrefix(rawFieldDesc, "*Optional*.") || strings.HasPrefix(rawFieldDesc, "_Optional_.")
			cleanFieldDesc := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(rawFieldDesc, "*Optional*."), "_Optional_."))

			propSchema, err := parseTypeExpr(typeExpr, cleanFieldDesc, typeNames)
			if err != nil {
				return nil, nil, fmt.Errorf("field %q: %w", fieldName, err)
			}
			propSchema.Description = cleanMarkdownInline(cleanFieldDesc)
			props[fieldName] = propSchema
			order = append(order, fieldName)
			if !optional {
				req = append(req, fieldName)
			}
		}
		return &openapi.Schema{
			Type:          "object",
			Description:   desc,
			Properties:    props,
			PropertyOrder: order,
			Required:      req,
		}, rawDescs, nil
	}

	var variants []*openapi.Schema
	seen := make(map[string]bool)
	for _, line := range strings.Split(md, "\n") {
		if m := unionBulletRe.FindStringSubmatch(line); len(m) == 2 {
			target, ok := typeNames[m[1]]
			if !ok {
				return nil, nil, fmt.Errorf("unknown union variant slug %q", m[1])
			}
			if !seen[target] {
				seen[target] = true
				variants = append(variants, &openapi.Schema{Ref: "#/components/schemas/" + target})
			}
		}
	}
	if len(variants) > 0 {
		var mixed []*openapi.Schema
		if unionStringRe.MatchString(desc) {
			mixed = append(mixed, &openapi.Schema{Type: "string"})
		}
		for _, m := range unionArrayRe.FindAllStringSubmatch(desc, -1) {
			for _, canonical := range typeNames {
				if strings.EqualFold(canonical, m[1]) {
					mixed = append(mixed, &openapi.Schema{
						Type:  "array",
						Items: &openapi.Schema{Ref: "#/components/schemas/" + canonical},
					})
					break
				}
			}
		}
		variants = append(mixed, variants...)
		return &openapi.Schema{
			Description: desc,
			OneOf:       variants,
		}, nil, nil
	}

	return &openapi.Schema{
		Type:        "object",
		Description: desc,
	}, nil, nil
}

func parseMethodShard(
	name, md string,
	typeNames map[string]string,
	directFile, transitiveFile map[string]bool,
) (*openapi.Operation, error) {
	prose, rows := extractTableAndProse(md, 4, "Parameter")
	cleanDesc := cleanProse(prose)

	retSchema, err := extractReturnSchema(prose, typeNames)
	if err != nil {
		return nil, err
	}

	op := &openapi.Operation{
		OperationID: name,
		Summary:     firstSentence(cleanDesc),
		Description: cleanDesc,
		Responses: map[string]*openapi.Response{
			"200": {
				Description: "Successful Telegram Bot API response",
				Content: map[string]*openapi.MediaType{
					"application/json": {
						Schema: envelopeSchema(retSchema),
					},
				},
				XUnwrapped: retSchema,
			},
		},
	}

	if len(rows) == 0 {
		return op, nil
	}

	props := make(map[string]*openapi.Schema, len(rows))
	order := make([]string, 0, len(rows))
	var req []string
	multipartMode := ""

	for _, r := range rows {
		paramName := strings.TrimSpace(r[0])
		typeExpr := strings.TrimSpace(r[1])
		reqCol := strings.ToLower(strings.TrimSpace(r[2]))
		rawDesc := strings.TrimSpace(r[3])

		pSchema, err := parseTypeExpr(typeExpr, rawDesc, typeNames)
		if err != nil {
			return nil, fmt.Errorf("param %q: %w", paramName, err)
		}
		pSchema.Description = cleanMarkdownInline(rawDesc)
		props[paramName] = pSchema
		order = append(order, paramName)
		if reqCol == "yes" || reqCol == "true" || reqCol == "required" {
			req = append(req, paramName)
		}

		mode := classifyParamFileMode(pSchema, directFile, transitiveFile)
		if mode == "attach" {
			multipartMode = "attach"
		} else if mode == "direct" && multipartMode == "" {
			multipartMode = "direct"
		}
	}

	bodySchema := &openapi.Schema{
		Type:          "object",
		Properties:    props,
		PropertyOrder: order,
		Required:      req,
	}
	content := map[string]*openapi.MediaType{
		"application/json": {Schema: bodySchema},
	}
	if multipartMode != "" {
		content["multipart/form-data"] = &openapi.MediaType{Schema: bodySchema}
		op.XMultipart = multipartMode
	}
	op.RequestBody = &openapi.RequestBody{
		Required: len(req) > 0,
		Content:  content,
	}
	return op, nil
}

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

func extractTableAndProse(md string, expectedCols int, firstHeader string) (string, [][]string) {
	lines := strings.Split(md, "\n")
	var proseLines []string
	var rows [][]string
	inTargetTable := false

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if !inTargetTable {
			if strings.HasPrefix(line, "|") && strings.HasSuffix(line, "|") {
				cells := splitRow(line, expectedCols)
				if len(cells) >= 2 && strings.EqualFold(strings.TrimSpace(cells[0]), firstHeader) {
					inTargetTable = true
					if i+1 < len(lines) && tableDividerRe.MatchString(strings.TrimSpace(lines[i+1])) {
						i++
					}
					continue
				}
			}
			proseLines = append(proseLines, lines[i])
			continue
		}

		// Inside target table: coalesce multi-line rows (trailing `\` line breaks inside cells)
		if strings.HasPrefix(line, "|") {
			if tableDividerRe.MatchString(line) {
				continue
			}
			acc := line
			for (!strings.HasSuffix(acc, "|") || strings.Count(acc, "|") < expectedCols+1) && i+1 < len(lines) {
				next := strings.TrimSpace(lines[i+1])
				if next == "" || strings.HasPrefix(next, "#") {
					break
				}
				acc = strings.TrimSpace(strings.TrimSuffix(acc, `\`))
				nextClean := strings.TrimSpace(strings.TrimPrefix(next, `\`))
				if nextClean != "" {
					acc += " " + nextClean
				}
				i++
			}
			cells := splitRow(acc, expectedCols)
			if len(cells) == expectedCols {
				rows = append(rows, cells)
				continue
			}
		}

		inTargetTable = false
		proseLines = append(proseLines, lines[i])
	}
	return strings.Join(proseLines, "\n"), rows
}

func splitRow(line string, expectedCols int) []string {
	inner := strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|")
	return strings.SplitN(inner, "|", expectedCols)
}

func cleanProse(prose string) string {
	var out []string
	for _, line := range strings.Split(prose, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "> Part of the") {
			continue
		}
		t = strings.TrimPrefix(t, ">")
		out = append(out, cleanMarkdownInline(strings.TrimSpace(t)))
	}
	return strings.Join(out, " ")
}

func cleanMarkdownInline(s string) string {
	s = html.UnescapeString(s)
	s = anyMdLinkRe.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "*", "")
	return strings.TrimSpace(s)
}

func firstSentence(s string) string {
	if idx := strings.Index(s, ". "); idx > 0 {
		return s[:idx+1]
	}
	return s
}

func cutPrefixFold(s, prefix string) (string, bool) {
	if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
		return s[len(prefix):], true
	}
	return s, false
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
