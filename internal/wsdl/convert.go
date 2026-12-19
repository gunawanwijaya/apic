package wsdl

import (
	"bytes"
	"encoding/json"
	"sort"

	"github.com/gunawanwijaya/apic/internal/depgraph"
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

// Result holds the compiled OpenAPI 3.2.1 JSON and optional failure-only
// dependency graph when Options.Partial is true and external imports failed.
type Result struct {
	Spec  []byte
	Graph *depgraph.Report
}

// ConvertToOpenAPI compiles a WSDL 1.1 or standalone XSD 1.0 document into
// canonical OpenAPI 3.2.1 JSON bytes.
func ConvertToOpenAPI(raw []byte, opts Options) ([]byte, error) {
	res, err := ConvertToOpenAPIWithReport(raw, opts)
	if err != nil {
		return nil, err
	}
	return res.Spec, nil
}

// ConvertToOpenAPIWithReport compiles WSDL 1.1 or XSD 1.0 into OpenAPI 3.2.1
// and returns a failure-only dependency graph when partial compilation prunes
// tainted schemas or operations.
func ConvertToOpenAPIWithReport(raw []byte, opts Options) (Result, error) {
	bundle, err := loadXMLBundle(raw, opts)
	if err != nil {
		return Result{}, err
	}

	compiler := newSchemaCompiler(bundle, opts.Partial)
	if err := compiler.compileAll(); err != nil {
		return Result{}, err
	}

	var doc map[string]any
	if bundle.isWSDL {
		doc, err = buildWSDLDocument(bundle, compiler)
		if err != nil {
			return Result{}, err
		}
	} else {
		doc = buildXSDDocument(bundle, compiler)
	}

	var graph *depgraph.Report
	if opts.Partial {
		graph = pruneWSDLPartial(doc, bundle.graph)
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return Result{}, err
	}
	return Result{Spec: buf.Bytes(), Graph: graph}, nil
}

func pruneWSDLPartial(doc map[string]any, gb *depgraph.Builder) *depgraph.Report {
	rep := gb.Build()
	if rep == nil {
		return nil
	}
	if comp, ok := doc["components"].(map[string]any); ok {
		if schemas, ok := comp["schemas"].(map[string]any); ok {
			for name := range schemas {
				if gb.IsBlocked(depgraph.SchemaID(name)) {
					delete(schemas, name)
				}
			}
		}
	}
	if paths, ok := doc["paths"].(map[string]any); ok {
		for p := range paths {
			if gb.IsBlocked(depgraph.OpID("POST " + p)) {
				delete(paths, p)
			}
		}
	}
	return rep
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

			opNodeID := depgraph.OpID("POST " + pathKey)
			bundle.graph.Register(opNodeID, depgraph.KindOperation, opID)
			compiler.ownerID = opNodeID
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
			compiler.ownerID = ""
		}
	}
	if !compiler.partial && compiler.firstErr != nil {
		return nil, compiler.firstErr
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
