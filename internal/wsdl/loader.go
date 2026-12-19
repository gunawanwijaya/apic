package wsdl

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/gunawanwijaya/apic/internal/depgraph"
)

const (
	maxImportFiles    = 256
	maxImportFileSize = 32 << 20
)

// Resolver loads external WSDL/XSD import targets without embedding OS or network I/O.
type Resolver func(ctx context.Context, target string) ([]byte, error)

// Options configures Sans-I/O WSDL 1.1 / XSD 1.0 compilation.
type Options struct {
	BaseRef  string
	Resolver Resolver
	Partial  bool
}

type docLoc struct {
	isURL  bool
	target string
	dir    string
}

type xsdDecl struct {
	name      qname
	node      *xmlNode
	targetNS  string
	elemQual  bool
	attrQual  bool
	isElement bool
}

type loadedBundle struct {
	isWSDL    bool
	root      *xmlNode
	wsdlDocs  []*xmlNode
	elements  map[qname]xsdDecl
	elemList  []qname
	types     map[qname]xsdDecl
	typeList  []qname
	missingNS map[string]string
	graph     *depgraph.Builder
}

type loader struct {
	resolver Resolver
	partial  bool
	loaded   map[string]bool
	bundle   *loadedBundle
}

func loadXMLBundle(raw []byte, opts Options) (*loadedBundle, error) {
	root, err := parseXML(raw)
	if err != nil {
		return nil, err
	}
	loc := parseBaseLoc(opts.BaseRef)

	l := &loader{
		resolver: opts.Resolver,
		partial:  opts.Partial,
		loaded:   make(map[string]bool),
		bundle: &loadedBundle{
			root:      root,
			elements:  make(map[qname]xsdDecl),
			types:     make(map[qname]xsdDecl),
			missingNS: make(map[string]string),
			graph:     depgraph.New(),
		},
	}

	switch {
	case root.Name.Space == nsWSDL20 || root.Name.Local == "description":
		return nil, fmt.Errorf("WSDL 2.0 is not supported (only WSDL 1.1 and XSD 1.0 are supported)")
	case root.Name.Space == nsWSDL11 || root.Name.Local == "definitions":
		l.bundle.isWSDL = true
		if err := l.ingestWSDL(root, loc); err != nil {
			return nil, err
		}
	case root.Name.Space == nsXSD && root.Name.Local == "schema":
		l.bundle.isWSDL = false
		if err := l.ingestSchema(root, loc, ""); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unsupported XML root <%s> (expected WSDL 1.1 <definitions> or XSD <schema>)", root.Name.Local)
	}
	return l.bundle, nil
}

func parseBaseLoc(baseRef string) docLoc {
	s := strings.TrimSpace(baseRef)
	switch {
	case strings.Contains(s, "://"):
		return docLoc{isURL: true, target: s}
	case s != "":
		cleaned := path.Clean(strings.ReplaceAll(s, "\\", "/"))
		return docLoc{target: cleaned, dir: path.Dir(cleaned)}
	default:
		return docLoc{dir: "."}
	}
}

func (l *loader) resolveTarget(curr docLoc, rawRef string) (docLoc, error) {
	ref := strings.TrimSpace(rawRef)
	if ref == "" {
		return docLoc{}, nil
	}
	if l.resolver == nil && !l.partial {
		return docLoc{}, fmt.Errorf("composite schema external import %q requires a resolver (pass -resolver <cmd>; implicit directory and network access are forbidden)", ref)
	}
	if strings.Contains(ref, "://") {
		if _, err := url.Parse(ref); err != nil {
			return docLoc{}, fmt.Errorf("invalid import URI %q: %w", ref, err)
		}
		return docLoc{isURL: true, target: ref}, nil
	}
	if curr.isURL {
		baseU, err := url.Parse(curr.target)
		if err != nil {
			return docLoc{}, fmt.Errorf("invalid base URL %q: %w", curr.target, err)
		}
		relU, err := url.Parse(ref)
		if err != nil {
			return docLoc{}, fmt.Errorf("invalid relative import %q: %w", ref, err)
		}
		resolved := baseU.ResolveReference(relU)
		return docLoc{isURL: true, target: resolved.String()}, nil
	}
	norm := strings.ReplaceAll(ref, "\\", "/")
	var resolved string
	if strings.HasPrefix(norm, "/") {
		resolved = path.Clean(norm)
	} else {
		base := curr.dir
		if base == "" {
			base = "."
		}
		resolved = path.Clean(path.Join(base, norm))
	}
	return docLoc{target: resolved, dir: path.Dir(resolved)}, nil
}

func (l *loader) fetchXML(loc docLoc, importNS string) (*xmlNode, bool, error) {
	if loc.target == "" {
		return nil, false, nil
	}
	if l.loaded[loc.target] {
		return nil, true, nil
	}
	if len(l.loaded) >= maxImportFiles {
		return nil, false, fmt.Errorf("exceeded maximum external import limit (%d)", maxImportFiles)
	}
	if l.resolver == nil {
		if l.partial {
			l.recordMissing(loc.target, importNS, "no resolver configured")
			return nil, true, nil
		}
		return nil, false, fmt.Errorf("composite schema external import %q requires a resolver (pass -resolver <cmd>; implicit directory and network access are forbidden)", loc.target)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	raw, err := l.resolver(ctx, loc.target)
	if err != nil {
		if errors.Is(err, depgraph.ErrPending) || !l.partial {
			return nil, false, fmt.Errorf("resolve external import %q: %w", loc.target, err)
		}
		l.recordMissing(loc.target, importNS, err.Error())
		return nil, true, nil
	}
	if len(raw) > maxImportFileSize {
		return nil, false, fmt.Errorf("external import %q exceeds max size (%d bytes)", loc.target, maxImportFileSize)
	}
	node, err := parseXML(raw)
	if err != nil {
		if l.partial {
			l.recordMissing(loc.target, importNS, fmt.Sprintf("parse XML: %v", err))
			return nil, true, nil
		}
		return nil, false, fmt.Errorf("parse external import %q: %w", loc.target, err)
	}
	l.loaded[loc.target] = true
	return node, false, nil
}

func (l *loader) recordMissing(target, importNS, reason string) {
	l.loaded[target] = true
	l.bundle.graph.AddMissingRef(target, reason)
	if importNS != "" {
		if _, exists := l.bundle.missingNS[importNS]; !exists {
			l.bundle.missingNS[importNS] = target
		}
	}
}

func (l *loader) ingestWSDL(def *xmlNode, loc docLoc) error {
	l.bundle.wsdlDocs = append(l.bundle.wsdlDocs, def)

	for _, imp := range def.children(nsWSDL11, "import") {
		ref := imp.attr("location")
		if ref == "" {
			continue
		}
		nextLoc, err := l.resolveTarget(loc, ref)
		if err != nil {
			return err
		}
		child, seen, err := l.fetchXML(nextLoc, imp.attr("namespace"))
		if err != nil || seen || child == nil {
			if err != nil {
				return err
			}
			continue
		}
		if child.Name.Space == nsXSD && child.Name.Local == "schema" {
			if err := l.ingestSchema(child, nextLoc, imp.attr("namespace")); err != nil {
				return err
			}
			continue
		}
		if child.Name.Space == nsWSDL11 || child.Name.Local == "definitions" {
			if err := l.ingestWSDL(child, nextLoc); err != nil {
				return err
			}
		}
	}

	for _, typesNode := range def.children(nsWSDL11, "types") {
		for _, schema := range typesNode.children(nsXSD, "schema") {
			if err := l.ingestSchema(schema, loc, def.attr("targetNamespace")); err != nil {
				return err
			}
		}
	}
	return nil
}

func (l *loader) ingestSchema(schema *xmlNode, loc docLoc, inheritedNS string) error {
	if len(schema.children(nsXSD, "redefine")) > 0 {
		return fmt.Errorf("xs:redefine is not supported")
	}

	tns := schema.attr("targetNamespace")
	if tns == "" {
		tns = inheritedNS
	}
	elemQual := schema.attr("elementFormDefault") == "qualified"
	attrQual := schema.attr("attributeFormDefault") == "qualified"

	for _, child := range schema.Children {
		if child.Name.Space != nsXSD {
			continue
		}
		switch child.Name.Local {
		case "import", "include":
			ref := child.attr("schemaLocation")
			if ref == "" {
				continue
			}
			nextLoc, err := l.resolveTarget(loc, ref)
			if err != nil {
				return err
			}
			impNS := child.attr("namespace")
			if impNS == "" && child.Name.Local == "include" {
				impNS = tns
			}
			impNode, seen, err := l.fetchXML(nextLoc, impNS)
			if err != nil {
				return err
			}
			if seen || impNode == nil {
				continue
			}
			passNS := child.attr("namespace")
			if child.Name.Local == "include" && passNS == "" {
				passNS = tns
			}
			if err := l.ingestSchema(impNode, nextLoc, passNS); err != nil {
				return err
			}
		case "element":
			if name := child.attr("name"); name != "" {
				qn := qname{Space: tns, Local: name}
				if _, exists := l.bundle.elements[qn]; !exists {
					l.bundle.elemList = append(l.bundle.elemList, qn)
				}
				l.bundle.elements[qn] = xsdDecl{
					name: qn, node: child, targetNS: tns,
					elemQual: elemQual, attrQual: attrQual, isElement: true,
				}
			}
		case "complexType", "simpleType":
			if name := child.attr("name"); name != "" {
				qn := qname{Space: tns, Local: name}
				if _, exists := l.bundle.types[qn]; !exists {
					l.bundle.typeList = append(l.bundle.typeList, qn)
				}
				l.bundle.types[qn] = xsdDecl{
					name: qn, node: child, targetNS: tns,
					elemQual: elemQual, attrQual: attrQual,
				}
			}
		}
	}
	return nil
}
