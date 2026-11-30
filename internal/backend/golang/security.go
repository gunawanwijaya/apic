package golang

import (
	"sort"
	"strings"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

func (e *emitter) buildSecuritySchemes() []securitySchemeView {
	if e.doc.Components == nil || len(e.doc.Components.SecuritySchemes) == 0 {
		return nil
	}
	seenFields := map[string]int{"OperationID": 1}
	var out []securitySchemeView
	for _, key := range sortedKeys(e.doc.Components.SecuritySchemes) {
		sc := e.doc.Components.SecuritySchemes[key]
		if sc == nil {
			continue
		}
		sv, ok := e.parseSecurityScheme(key, sc, seenFields)
		if !ok {
			continue
		}
		if sv.Kind == "bearer" {
			e.hasBearerAuth = true
		}
		out = append(out, sv)
	}
	return out
}

func (e *emitter) parseSecurityScheme(key string, sc *openapi.SecurityScheme, seenFields map[string]int) (securitySchemeView, bool) {
	ident := toExportedIdent(key)
	tBase := ident
	if !strings.HasSuffix(tBase, "Transport") {
		tBase += "Transport"
	}

	switch strings.ToLower(strings.TrimSpace(sc.Type)) {
	case "http":
		switch strings.ToLower(strings.TrimSpace(sc.Scheme)) {
		case "bearer":
			return securitySchemeView{
				Key:           key,
				Kind:          "bearer",
				TransportName: e.uniqueTypeName(tBase),
				FieldName:     uniqueFieldName(ident, seenFields),
			}, true
		case "basic":
			return securitySchemeView{
				Key:           key,
				Kind:          "basic",
				TransportName: e.uniqueTypeName(tBase),
				UserField:     uniqueFieldName(ident+"Username", seenFields),
				PassField:     uniqueFieldName(ident+"Password", seenFields),
			}, true
		}
	case "oauth2", "openidconnect":
		return securitySchemeView{
			Key:           key,
			Kind:          "bearer",
			TransportName: e.uniqueTypeName(tBase),
			FieldName:     uniqueFieldName(ident, seenFields),
		}, true
	case "apikey":
		in := strings.ToLower(strings.TrimSpace(sc.In))
		if sc.Name == "" || (in != "header" && in != "query" && in != "cookie") {
			return securitySchemeView{}, false
		}
		return securitySchemeView{
			Key:           key,
			Kind:          "apiKey",
			In:            in,
			ParamName:     sc.Name,
			TransportName: e.uniqueTypeName(tBase),
			FieldName:     uniqueFieldName(ident, seenFields),
		}, true
	}
	return securitySchemeView{}, false
}

func (e *emitter) resolveMethodSecurity(op *openapi.Operation, supported map[string]bool) (bool, []string) {
	if len(supported) == 0 {
		return false, nil
	}

	var reqs []map[string][]string
	if op.Security != nil {
		if len(*op.Security) == 0 {
			return false, nil
		}
		reqs = *op.Security
	} else if len(e.doc.Security) > 0 {
		reqs = e.doc.Security
	} else {
		return false, nil
	}

	seen := make(map[string]bool)
	var schemes []string
	for _, req := range reqs {
		if len(req) == 0 {
			return false, nil
		}
		for k := range req {
			if supported[k] && !seen[k] {
				seen[k] = true
				schemes = append(schemes, k)
			}
		}
	}
	if len(schemes) == 0 {
		return false, nil
	}
	sort.Strings(schemes)
	return true, schemes
}
