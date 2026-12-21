package wsdl

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gunawanwijaya/apic/internal/depgraph"
)

const nsXML = "http://www.w3.org/XML/1998/namespace"

type schemaCompiler struct {
	bundle    *loadedBundle
	partial   bool
	ownerID   string
	firstErr  error
	typeNames map[qname]string
	elemNames map[qname]string
	schemas   map[string]any
	usedNames map[string]bool
}

func newSchemaCompiler(b *loadedBundle, partial bool) *schemaCompiler {
	sc := &schemaCompiler{
		bundle:    b,
		partial:   partial,
		typeNames: make(map[qname]string, len(b.types)),
		elemNames: make(map[qname]string, len(b.elements)),
		schemas:   make(map[string]any),
		usedNames: make(map[string]bool),
	}
	sc.assignNames()
	return sc
}

func (sc *schemaCompiler) assignNames() {
	localCount := make(map[string]int)
	for _, qn := range sc.bundle.typeList {
		localCount[qn.Local]++
	}
	for _, qn := range sc.bundle.elemList {
		localCount[qn.Local]++
	}

	alloc := func(qn qname) string {
		base := sanitizeIdent(qn.Local)
		if localCount[qn.Local] > 1 && qn.Space != "" {
			if pfx := nsShortTag(qn.Space); pfx != "" {
				base = pfx + "_" + base
			}
		}
		cand := base
		for i := 2; sc.usedNames[cand]; i++ {
			cand = fmt.Sprintf("%s%d", base, i)
		}
		sc.usedNames[cand] = true
		return cand
	}

	for _, qn := range sc.bundle.typeList {
		sc.typeNames[qn] = alloc(qn)
	}
	for _, qn := range sc.bundle.elemList {
		sc.elemNames[qn] = alloc(qn)
	}
}

func (sc *schemaCompiler) compileAll() error {
	for _, qn := range sc.bundle.typeList {
		decl := sc.bundle.types[qn]
		name := sc.typeNames[qn]
		sc.ownerID = depgraph.SchemaID(name)
		sc.bundle.graph.Register(sc.ownerID, depgraph.KindSchema, name)
		sc.schemas[name] = sc.compileTypeDecl(decl)
	}
	for _, qn := range sc.bundle.elemList {
		decl := sc.bundle.elements[qn]
		name := sc.elemNames[qn]
		sc.ownerID = depgraph.SchemaID(name)
		sc.bundle.graph.Register(sc.ownerID, depgraph.KindSchema, name)
		s := sc.compileElementBody(decl.node, decl.targetNS, decl.elemQual, decl.attrQual)
		if _, hasRef := s["$ref"]; !hasRef {
			xmlMeta := map[string]any{"name": qn.Local}
			if qn.Space != "" {
				xmlMeta["namespace"] = qn.Space
			}
			s["xml"] = xmlMeta
		}
		sc.schemas[name] = s
	}
	sc.ownerID = ""
	if !sc.partial && sc.firstErr != nil {
		return sc.firstErr
	}
	return nil
}

func (sc *schemaCompiler) noteUnresolved(qn qname, kind string) {
	label := qn.Local
	if qn.Space != "" {
		label = "{" + qn.Space + "}" + qn.Local
	}
	reason := fmt.Sprintf("unresolved XML %s %s", kind, label)
	if !sc.partial {
		if sc.firstErr == nil {
			sc.firstErr = fmt.Errorf("%s", reason)
		}
		return
	}
	if target, ok := sc.bundle.missingNS[qn.Space]; ok {
		sc.bundle.graph.AddDep(sc.ownerID, depgraph.RefID(target))
		return
	}
	symID := depgraph.SymbolID(label)
	sc.bundle.graph.MarkMissing(symID, depgraph.KindSymbol, label, reason)
	sc.bundle.graph.AddDep(sc.ownerID, symID)
}

func (sc *schemaCompiler) refForElement(qn qname) (map[string]any, bool) {
	if name, ok := sc.elemNames[qn]; ok {
		sc.bundle.graph.AddDep(sc.ownerID, depgraph.SchemaID(name))
		return map[string]any{"$ref": "#/components/schemas/" + name}, true
	}
	return nil, false
}

func (sc *schemaCompiler) refForType(qn qname) map[string]any {
	if qn.Space == nsXSD {
		return mapXSDPrimitive(qn.Local)
	}
	if qn.Space == nsXML {
		return map[string]any{"type": "string"}
	}
	if name, ok := sc.typeNames[qn]; ok {
		sc.bundle.graph.AddDep(sc.ownerID, depgraph.SchemaID(name))
		return map[string]any{"$ref": "#/components/schemas/" + name}
	}
	if name, ok := sc.elemNames[qn]; ok {
		sc.bundle.graph.AddDep(sc.ownerID, depgraph.SchemaID(name))
		return map[string]any{"$ref": "#/components/schemas/" + name}
	}
	sc.noteUnresolved(qn, "type")
	return map[string]any{"type": "string"}
}

func (sc *schemaCompiler) compileTypeDecl(decl xsdDecl) map[string]any {
	if decl.node.Name.Local == "simpleType" {
		return sc.compileSimpleType(decl.node, decl.targetNS)
	}
	return sc.compileComplexType(decl.node, decl.targetNS, decl.elemQual, decl.attrQual)
}

func (sc *schemaCompiler) compileSimpleType(node *xmlNode, tns string) map[string]any {
	if rest := node.firstChild(nsXSD, "restriction"); rest != nil {
		base := sc.refForType(rest.resolveQName(rest.attr("base"), tns))
		out := cloneMap(base)
		sc.applyFacets(out, rest)
		if doc := node.documentation(); doc != "" {
			out["description"] = doc
		}
		return out
	}
	if union := node.firstChild(nsXSD, "union"); union != nil {
		var branches []any
		for _, tok := range strings.Fields(union.attr("memberTypes")) {
			branches = append(branches, sc.refForType(union.resolveQName(tok, tns)))
		}
		for _, st := range union.children(nsXSD, "simpleType") {
			branches = append(branches, sc.compileSimpleType(st, tns))
		}
		if len(branches) == 1 {
			return branches[0].(map[string]any)
		}
		out := map[string]any{"anyOf": branches}
		if doc := node.documentation(); doc != "" {
			out["description"] = doc
		}
		return out
	}
	if list := node.firstChild(nsXSD, "list"); list != nil {
		var item map[string]any
		if it := list.attr("itemType"); it != "" {
			item = sc.refForType(list.resolveQName(it, tns))
		} else if st := list.firstChild(nsXSD, "simpleType"); st != nil {
			item = sc.compileSimpleType(st, tns)
		} else {
			item = map[string]any{"type": "string"}
		}
		return map[string]any{"type": "array", "items": item}
	}
	return map[string]any{"type": "string"}
}

func (sc *schemaCompiler) compileComplexType(node *xmlNode, tns string, elemQual, attrQual bool) map[string]any {
	if scNode := node.firstChild(nsXSD, "simpleContent"); scNode != nil {
		return sc.compileSimpleContent(node, scNode, tns, attrQual)
	}
	if ccNode := node.firstChild(nsXSD, "complexContent"); ccNode != nil {
		return sc.compileComplexContent(node, ccNode, tns, elemQual, attrQual)
	}
	obj := sc.compileObjectMembers(node, tns, elemQual, attrQual)
	if node.attr("mixed") == "true" {
		obj["x-xml-mixed"] = true
	}
	if doc := node.documentation(); doc != "" {
		obj["description"] = doc
	}
	return obj
}

func (sc *schemaCompiler) compileSimpleContent(owner, scNode *xmlNode, tns string, attrQual bool) map[string]any {
	der := scNode.firstChild(nsXSD, "extension")
	if der == nil {
		der = scNode.firstChild(nsXSD, "restriction")
	}
	props := make(map[string]any)
	req := []string{"value"}
	if der != nil {
		base := sc.refForType(der.resolveQName(der.attr("base"), tns))
		valSchema := cloneMap(base)
		if der.Name.Local == "restriction" {
			sc.applyFacets(valSchema, der)
		}
		if _, hasRef := valSchema["$ref"]; hasRef {
			valSchema = map[string]any{"allOf": []any{valSchema}, "xml": map[string]any{"nodeType": "text"}}
		} else {
			valSchema["xml"] = map[string]any{"nodeType": "text"}
		}
		props["value"] = valSchema
		sc.collectAttributes(der, tns, attrQual, props, &req)
	}
	out := map[string]any{"type": "object", "properties": props, "required": dedupStrings(req)}
	if doc := owner.documentation(); doc != "" {
		out["description"] = doc
	}
	return out
}

func (sc *schemaCompiler) compileComplexContent(owner, ccNode *xmlNode, tns string, elemQual, attrQual bool) map[string]any {
	der := ccNode.firstChild(nsXSD, "extension")
	if der == nil {
		der = ccNode.firstChild(nsXSD, "restriction")
	}
	if der == nil {
		return map[string]any{"type": "object"}
	}
	baseRef := sc.refForType(der.resolveQName(der.attr("base"), tns))
	extObj := sc.compileObjectMembers(der, tns, elemQual, attrQual)
	if len(extObj) == 1 && extObj["type"] == "object" {
		return baseRef
	}
	out := map[string]any{"allOf": []any{baseRef, extObj}}
	if owner.attr("mixed") == "true" {
		out["x-xml-mixed"] = true
	}
	if doc := owner.documentation(); doc != "" {
		out["description"] = doc
	}
	return out
}

func (sc *schemaCompiler) compileObjectMembers(container *xmlNode, tns string, elemQual, attrQual bool) map[string]any {
	props := make(map[string]any)
	var req []string
	var choices []any

	sc.collectParticles(container, tns, elemQual, attrQual, props, &req, &choices, false)
	sc.collectAttributes(container, tns, attrQual, props, &req)

	out := map[string]any{"type": "object"}
	if len(props) > 0 {
		out["properties"] = props
	}
	if len(req) > 0 {
		out["required"] = dedupStrings(req)
	}
	if len(choices) == 1 && len(props) == 0 {
		return choices[0].(map[string]any)
	}
	if len(choices) > 0 {
		allOf := make([]any, 0, len(choices)+1)
		if len(props) > 0 {
			allOf = append(allOf, out)
		}
		allOf = append(allOf, choices...)
		return map[string]any{"allOf": allOf}
	}
	return out
}

func (sc *schemaCompiler) collectParticles(node *xmlNode, tns string, elemQual, attrQual bool, props map[string]any, req *[]string, choices *[]any, optionalParent bool) {
	for _, c := range node.Children {
		if c.Name.Space != nsXSD {
			continue
		}
		minOpt := optionalParent || c.attr("minOccurs") == "0"
		switch c.Name.Local {
		case "sequence", "all":
			sc.collectParticles(c, tns, elemQual, attrQual, props, req, choices, minOpt)
		case "choice":
			var opts []any
			for _, branch := range c.Children {
				if branch.Name.Space != nsXSD {
					continue
				}
				switch branch.Name.Local {
				case "element":
					bProps := make(map[string]any)
					var bReq []string
					name, s, isReq := sc.compileParticleElement(branch, tns, elemQual, attrQual, false)
					if name != "" {
						bProps[name] = s
						if isReq && !minOpt {
							bReq = append(bReq, name)
						}
						bObj := map[string]any{"type": "object", "properties": bProps}
						if len(bReq) > 0 {
							bObj["required"] = bReq
						}
						opts = append(opts, bObj)
					}
				case "sequence", "all":
					bProps := make(map[string]any)
					var bReq []string
					var bChoices []any
					sc.collectParticles(branch, tns, elemQual, attrQual, bProps, &bReq, &bChoices, minOpt)
					bObj := map[string]any{"type": "object", "properties": bProps}
					if len(bReq) > 0 {
						bObj["required"] = dedupStrings(bReq)
					}
					opts = append(opts, bObj)
				}
			}
			if len(opts) > 0 {
				*choices = append(*choices, map[string]any{"oneOf": opts})
			}
		case "element":
			name, s, isReq := sc.compileParticleElement(c, tns, elemQual, attrQual, minOpt)
			if name != "" {
				props[name] = s
				if isReq {
					*req = append(*req, name)
				}
			}
		}
	}
}

func (sc *schemaCompiler) compileParticleElement(el *xmlNode, tns string, elemQual, attrQual, optionalParent bool) (string, map[string]any, bool) {
	name := el.attr("name")
	var schema map[string]any
	if refAttr := el.attr("ref"); refAttr != "" {
		qn := el.resolveQName(refAttr, tns)
		if name == "" {
			name = qn.Local
		}
		if refS, ok := sc.refForElement(qn); ok {
			schema = refS
		} else {
			schema = sc.refForType(qn)
		}
	} else {
		schema = sc.compileElementBody(el, tns, elemQual, attrQual)
	}
	if name == "" {
		return "", nil, false
	}

	minOcc := 1
	if rawMin := el.attr("minOccurs"); rawMin != "" {
		if n, err := strconv.Atoi(rawMin); err == nil {
			minOcc = n
		}
	}
	maxOccStr := el.attr("maxOccurs")
	isArray := maxOccStr == "unbounded"
	maxOcc := 1
	if !isArray && maxOccStr != "" {
		if n, err := strconv.Atoi(maxOccStr); err == nil {
			maxOcc = n
			isArray = n > 1
		}
	}
	if isArray {
		arr := map[string]any{"type": "array", "items": schema}
		if minOcc > 0 && !optionalParent {
			arr["minItems"] = minOcc
		}
		if maxOccStr != "unbounded" && maxOcc > 1 {
			arr["maxItems"] = maxOcc
		}
		schema = arr
	}
	return name, schema, !optionalParent && minOcc > 0
}

func (sc *schemaCompiler) compileElementBody(el *xmlNode, tns string, elemQual, attrQual bool) map[string]any {
	var schema map[string]any
	if typeAttr := el.attr("type"); typeAttr != "" {
		schema = sc.refForType(el.resolveQName(typeAttr, tns))
	} else if ct := el.firstChild(nsXSD, "complexType"); ct != nil {
		schema = sc.compileComplexType(ct, tns, elemQual, attrQual)
	} else if st := el.firstChild(nsXSD, "simpleType"); st != nil {
		schema = sc.compileSimpleType(st, tns)
	} else {
		schema = map[string]any{"type": "object"}
	}

	if defVal := el.attr("default"); defVal != "" {
		if _, hasRef := schema["$ref"]; !hasRef {
			schema["default"] = defVal
		}
	}
	if doc := el.documentation(); doc != "" {
		if _, hasRef := schema["$ref"]; !hasRef {
			schema["description"] = doc
		}
	}
	if el.attr("nillable") == "true" {
		schema = makeNullable(schema)
	}
	return schema
}

func (sc *schemaCompiler) collectAttributes(container *xmlNode, tns string, attrQual bool, props map[string]any, req *[]string) {
	for _, a := range container.children(nsXSD, "attribute") {
		name := a.attr("name")
		if name == "" {
			continue
		}
		var s map[string]any
		if typeAttr := a.attr("type"); typeAttr != "" {
			s = sc.refForType(a.resolveQName(typeAttr, tns))
		} else if st := a.firstChild(nsXSD, "simpleType"); st != nil {
			s = sc.compileSimpleType(st, tns)
		} else {
			s = map[string]any{"type": "string"}
		}
		xmlMeta := map[string]any{"name": name, "attribute": true}
		if attrQual && tns != "" {
			xmlMeta["namespace"] = tns
		}
		if _, hasRef := s["$ref"]; hasRef {
			s = map[string]any{"allOf": []any{s}, "xml": xmlMeta}
		} else {
			s["xml"] = xmlMeta
		}
		if def := a.attr("default"); def != "" {
			s["default"] = def
		}
		if a.attr("use") == "required" {
			*req = append(*req, name)
		}
		props[name] = s
	}
}
