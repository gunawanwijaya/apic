package wsdl

import (
	"fmt"
	"sort"
	"strings"
)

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
		compiler.noteUnresolved(p.Element, "element")
		return map[string]any{"type": "object"}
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
