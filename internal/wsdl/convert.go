package wsdl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type wsdlPart struct {
	Name    string
	Element qname
	Type    qname
}

type wsdlPortOp struct {
	Name   string
	Input  qname
	Output qname
	Faults map[string]qname
	Doc    string
}

type wsdlBoundOp struct {
	Name    string
	Action  string
	Style   string
	Headers []wsdlHeader
}

type wsdlHeader struct {
	Message qname
	Part    string
}

type wsdlBinding struct {
	Name        qname
	PortType    qname
	Style       string
	SOAPVersion string
	Ops         map[string]*wsdlBoundOp
}

type wsdlEndpoint struct {
	Service string
	Port    string
	Binding qname
	Address string
}

// ConvertToOpenAPI compiles a WSDL 1.1 or standalone XSD 1.0 document into
// canonical OpenAPI 3.2.1 JSON bytes.
func ConvertToOpenAPI(raw []byte, opts Options) ([]byte, error) {
	bundle, err := loadXMLBundle(raw, opts)
	if err != nil {
		return nil, err
	}

	compiler := newSchemaCompiler(bundle)
	compiler.compileAll()

	var doc map[string]any
	if bundle.isWSDL {
		doc, err = buildWSDLDocument(bundle, compiler)
		if err != nil {
			return nil, err
		}
	} else {
		doc = buildXSDDocument(bundle, compiler)
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func buildXSDDocument(bundle *loadedBundle, compiler *schemaCompiler) map[string]any {
	tns := bundle.root.attr("targetNamespace")
	title := nsShortTag(tns)
	if title == "" || title == "Schema" {
		title = "XML Schema"
	}
	info := map[string]any{
		"title":   title,
		"version": "1.0.0",
	}
	if doc := bundle.root.documentation(); doc != "" {
		info["description"] = doc
	} else if tns != "" {
		info["description"] = "Compiled from XSD targetNamespace " + tns
	}
	return map[string]any{
		"openapi": "3.2.1",
		"info":    info,
		"paths":   map[string]any{},
		"components": map[string]any{
			"schemas": compiler.schemas,
		},
	}
}

func buildWSDLDocument(bundle *loadedBundle, compiler *schemaCompiler) (map[string]any, error) {
	messages := make(map[qname][]wsdlPart)
	portTypes := make(map[qname]map[string]*wsdlPortOp)
	bindings := make(map[qname]*wsdlBinding)
	var bindingOrder []qname
	var endpoints []wsdlEndpoint

	for _, def := range bundle.wsdlDocs {
		tns := def.attr("targetNamespace")
		for _, msg := range def.children(nsWSDL11, "message") {
			mqn := qname{Space: tns, Local: msg.attr("name")}
			var parts []wsdlPart
			for _, p := range msg.children(nsWSDL11, "part") {
				parts = append(parts, wsdlPart{
					Name:    p.attr("name"),
					Element: p.resolveQName(p.attr("element"), tns),
					Type:    p.resolveQName(p.attr("type"), tns),
				})
			}
			messages[mqn] = parts
		}

		for _, pt := range def.children(nsWSDL11, "portType") {
			ptQN := qname{Space: tns, Local: pt.attr("name")}
			ops := make(map[string]*wsdlPortOp)
			for _, op := range pt.children(nsWSDL11, "operation") {
				pop := &wsdlPortOp{
					Name:   op.attr("name"),
					Faults: make(map[string]qname),
					Doc:    op.documentation(),
				}
				if in := op.firstChild(nsWSDL11, "input"); in != nil {
					pop.Input = in.resolveQName(in.attr("message"), tns)
				}
				if out := op.firstChild(nsWSDL11, "output"); out != nil {
					pop.Output = out.resolveQName(out.attr("message"), tns)
				}
				for _, flt := range op.children(nsWSDL11, "fault") {
					pop.Faults[flt.attr("name")] = flt.resolveQName(flt.attr("message"), tns)
				}
				ops[pop.Name] = pop
			}
			portTypes[ptQN] = ops
		}

		for _, bNode := range def.children(nsWSDL11, "binding") {
			b, err := parseBinding(bNode, tns)
			if err != nil {
				return nil, err
			}
			if b == nil {
				continue
			}
			if _, exists := bindings[b.Name]; !exists {
				bindingOrder = append(bindingOrder, b.Name)
			}
			bindings[b.Name] = b
		}

		for _, svc := range def.children(nsWSDL11, "service") {
			svcName := svc.attr("name")
			for _, port := range svc.children(nsWSDL11, "port") {
				addr := ""
				if sa := port.firstChild(nsSOAP11, "address"); sa != nil {
					addr = sa.attr("location")
				} else if sa := port.firstChild(nsSOAP12, "address"); sa != nil {
					addr = sa.attr("location")
				}
				endpoints = append(endpoints, wsdlEndpoint{
					Service: svcName,
					Port:    port.attr("name"),
					Binding: port.resolveQName(port.attr("binding"), tns),
					Address: addr,
				})
			}
		}
	}

	endpointByBinding := make(map[qname]wsdlEndpoint, len(endpoints))
	var servers []any
	seenServers := make(map[string]bool)
	for _, ep := range endpoints {
		if _, exists := endpointByBinding[ep.Binding]; !exists {
			endpointByBinding[ep.Binding] = ep
		}
		if ep.Address != "" && !seenServers[ep.Address] {
			seenServers[ep.Address] = true
			servers = append(servers, map[string]any{"url": ep.Address})
		}
	}

	paths := make(map[string]any)
	usedOpIDs := make(map[string]bool)
	for _, bqn := range bindingOrder {
		b := bindings[bqn]
		ptOps := portTypes[b.PortType]
		ep := endpointByBinding[b.Name]
		mediaType := "application/xml"
		if b.SOAPVersion == "1.2" {
			mediaType = "application/soap+xml"
		}

		opNames := make([]string, 0, len(b.Ops))
		for name := range b.Ops {
			opNames = append(opNames, name)
		}
		sort.Strings(opNames)

		for _, opName := range opNames {
			bop := b.Ops[opName]
			pop := ptOps[opName]
			if pop == nil {
				continue
			}
			pathKey := "/" + b.PortType.Local + "/" + opName
			if b.PortType.Local == "" {
				pathKey = "/" + opName
			}
			opID := opName
			if usedOpIDs[opID] {
				opID = b.PortType.Local + "_" + opName
			}
			usedOpIDs[opID] = true

			xSoap := map[string]any{
				"version":   b.SOAPVersion,
				"binding":   b.Name.Local,
				"portType":  b.PortType.Local,
				"operation": opName,
				"action":    bop.Action,
				"style":     bop.Style,
				"namespace": b.Name.Space,
			}
			if ep.Service != "" {
				xSoap["service"] = ep.Service
			}
			if ep.Port != "" {
				xSoap["port"] = ep.Port
			}
			if ep.Address != "" {
				xSoap["endpoint"] = ep.Address
			}

			opObj := map[string]any{
				"operationId": opID,
				"x-soap":      xSoap,
			}
			if pop.Doc != "" {
				opObj["description"] = pop.Doc
			}
			if len(bop.Headers) > 0 {
				var hdrs []any
				for _, h := range bop.Headers {
					hdrEntry := map[string]any{"name": h.Part, "in": "header", "schema": map[string]any{"type": "string"}}
					if hs := schemaForMessagePart(messages[h.Message], h.Part, compiler); hs != nil {
						hdrEntry["schema"] = hs
					}
					hdrs = append(hdrs, hdrEntry)
				}
				opObj["parameters"] = hdrs
			}
			if inSchema := schemaForMessage(messages[pop.Input], compiler); inSchema != nil {
				opObj["requestBody"] = map[string]any{
					"required": true,
					"content": map[string]any{
						mediaType: map[string]any{"schema": inSchema},
					},
				}
			}

			responses := make(map[string]any)
			if outSchema := schemaForMessage(messages[pop.Output], compiler); outSchema != nil {
				responses["200"] = map[string]any{
					"description": "SOAP response",
					"content": map[string]any{
						mediaType: map[string]any{"schema": outSchema},
					},
				}
			} else {
				responses["200"] = map[string]any{"description": "SOAP response"}
			}
			if faultSchema := schemaForFaults(pop.Faults, messages, compiler); faultSchema != nil {
				responses["500"] = map[string]any{
					"description": "SOAP fault",
					"content": map[string]any{
						mediaType: map[string]any{"schema": faultSchema},
					},
				}
			}
			opObj["responses"] = responses
			paths[pathKey] = map[string]any{"post": opObj}
		}
	}

	title := bundle.root.attr("name")
	if title == "" && len(endpoints) > 0 {
		title = endpoints[0].Service
	}
	if title == "" {
		title = nsShortTag(bundle.root.attr("targetNamespace"))
	}
	if title == "" {
		title = "WSDL Service"
	}
	info := map[string]any{
		"title":   title,
		"version": "1.0.0",
	}
	if doc := bundle.root.documentation(); doc != "" {
		info["description"] = doc
	}

	doc := map[string]any{
		"openapi": "3.2.1",
		"info":    info,
		"paths":   paths,
		"components": map[string]any{
			"schemas": compiler.schemas,
		},
	}
	if len(servers) > 0 {
		doc["servers"] = servers
	}
	return doc, nil
}

func parseBinding(bNode *xmlNode, tns string) (*wsdlBinding, error) {
	var soapNS, soapVer, defaultStyle string
	if sb := bNode.firstChild(nsSOAP11, "binding"); sb != nil {
		soapNS, soapVer, defaultStyle = nsSOAP11, "1.1", sb.attr("style")
	} else if sb := bNode.firstChild(nsSOAP12, "binding"); sb != nil {
		soapNS, soapVer, defaultStyle = nsSOAP12, "1.2", sb.attr("style")
	} else {
		return nil, nil
	}
	if defaultStyle == "" {
		defaultStyle = "document"
	}
	if !strings.EqualFold(defaultStyle, "document") {
		return nil, fmt.Errorf("SOAP binding %q uses unsupported style %q (only document/literal is supported)", bNode.attr("name"), defaultStyle)
	}

	b := &wsdlBinding{
		Name:        qname{Space: tns, Local: bNode.attr("name")},
		PortType:    bNode.resolveQName(bNode.attr("type"), tns),
		Style:       "document",
		SOAPVersion: soapVer,
		Ops:         make(map[string]*wsdlBoundOp),
	}

	for _, op := range bNode.children(nsWSDL11, "operation") {
		opName := op.attr("name")
		bop := &wsdlBoundOp{Name: opName, Style: defaultStyle}
		if sop := op.firstChild(soapNS, "operation"); sop != nil {
			bop.Action = sop.attr("soapAction")
			if st := sop.attr("style"); st != "" {
				if !strings.EqualFold(st, "document") {
					return nil, fmt.Errorf("SOAP operation %q uses unsupported style %q (only document/literal is supported)", opName, st)
				}
				bop.Style = "document"
			}
		}
		for _, dir := range []string{"input", "output"} {
			dn := op.firstChild(nsWSDL11, dir)
			if dn == nil {
				continue
			}
			if body := dn.firstChild(soapNS, "body"); body != nil {
				if use := body.attr("use"); use != "" && !strings.EqualFold(use, "literal") {
					return nil, fmt.Errorf("SOAP operation %q %s uses unsupported encoding %q (only document/literal is supported)", opName, dir, use)
				}
			}
			if dir == "input" {
				for _, hdr := range dn.children(soapNS, "header") {
					if use := hdr.attr("use"); use != "" && !strings.EqualFold(use, "literal") {
						return nil, fmt.Errorf("SOAP operation %q header uses unsupported encoding %q", opName, use)
					}
					bop.Headers = append(bop.Headers, wsdlHeader{
						Message: hdr.resolveQName(hdr.attr("message"), tns),
						Part:    hdr.attr("part"),
					})
				}
			}
		}
		b.Ops[opName] = bop
	}
	return b, nil
}

func schemaForMessage(parts []wsdlPart, compiler *schemaCompiler) map[string]any {
	if len(parts) == 0 {
		return nil
	}
	if len(parts) == 1 {
		return schemaForPart(parts[0], compiler)
	}
	props := make(map[string]any, len(parts))
	req := make([]string, 0, len(parts))
	for _, p := range parts {
		if p.Name == "" {
			continue
		}
		props[p.Name] = schemaForPart(p, compiler)
		req = append(req, p.Name)
	}
	sort.Strings(req)
	return map[string]any{"type": "object", "properties": props, "required": req}
}

func schemaForMessagePart(parts []wsdlPart, partName string, compiler *schemaCompiler) map[string]any {
	for _, p := range parts {
		if p.Name == partName {
			return schemaForPart(p, compiler)
		}
	}
	return nil
}

func schemaForPart(p wsdlPart, compiler *schemaCompiler) map[string]any {
	if p.Element.Local != "" {
		if ref, ok := compiler.refForElement(p.Element); ok {
			return ref
		}
	}
	if p.Type.Local != "" {
		return compiler.refForType(p.Type)
	}
	return map[string]any{"type": "object"}
}

func schemaForFaults(faults map[string]qname, messages map[qname][]wsdlPart, compiler *schemaCompiler) map[string]any {
	if len(faults) == 0 {
		return nil
	}
	names := make([]string, 0, len(faults))
	for k := range faults {
		names = append(names, k)
	}
	sort.Strings(names)
	var branches []any
	for _, name := range names {
		if s := schemaForMessage(messages[faults[name]], compiler); s != nil {
			branches = append(branches, s)
		}
	}
	if len(branches) == 0 {
		return nil
	}
	if len(branches) == 1 {
		return branches[0].(map[string]any)
	}
	return map[string]any{"oneOf": branches}
}
