package golang

import (
	"strings"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func parseServerSpec(servers []openapi.Server) serverSpecView {
	if len(servers) == 0 || servers[0].URL == "" {
		return serverSpecView{DefaultBaseURL: "http://localhost:8080"}
	}
	rawURL := strings.TrimRight(servers[0].URL, "/")
	sv := serverSpecView{DefaultBaseURL: rawURL}

	seenVars := make(map[string]bool)
	scan := rawURL
	for {
		openIdx := strings.IndexByte(scan, '{')
		if openIdx < 0 {
			break
		}
		closeIdx := strings.IndexByte(scan[openIdx+1:], '}')
		if closeIdx < 0 {
			break
		}
		vName := scan[openIdx+1 : openIdx+1+closeIdx]
		if vName != "" && !seenVars[vName] {
			seenVars[vName] = true
			sv.Variables = append(sv.Variables, vName)
		}
		scan = scan[openIdx+1+closeIdx+1:]
	}

	if schemeEnd := strings.Index(rawURL, "://"); schemeEnd >= 0 {
		if _, pathPart, hasPath := strings.Cut(rawURL[schemeEnd+3:], "/"); hasPath {
			firstSeg, _, _ := strings.Cut(pathPart, "/")
			openIdx := strings.IndexByte(firstSeg, '{')
			closeIdx := strings.IndexByte(firstSeg, '}')
			if openIdx >= 0 && closeIdx > openIdx {
				sv.HasPathToken = true
				sv.SegmentPrefix = firstSeg[:openIdx]
			}
		}
	}
	return sv
}

func buildEnvelopeView(doc *openapi.Document) *envelopeView {
	if doc.XEnvelope == nil {
		return nil
	}
	prefix := strings.ToLower(strings.TrimSpace(doc.Info.Title))
	if prefix == "" {
		prefix = "api"
	}
	ev := &envelopeView{
		ErrorPrefix:      prefix + " error",
		OKField:          doc.XEnvelope.OKField,
		ResultField:      doc.XEnvelope.ResultField,
		ErrorCodeField:   doc.XEnvelope.ErrorCodeField,
		DescriptionField: doc.XEnvelope.DescriptionField,
		ParametersField:  doc.XEnvelope.ParametersField,
	}
	if ps := doc.XEnvelope.ParametersSchema; ps != "" && doc.Components != nil && doc.Components.Schemas[ps] != nil {
		ev.ParametersType = ps
	}
	return ev
}
