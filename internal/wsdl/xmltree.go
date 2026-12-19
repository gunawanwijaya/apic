package wsdl

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

const (
	nsWSDL11 = "http://schemas.xmlsoap.org/wsdl/"
	nsWSDL20 = "http://www.w3.org/ns/wsdl"
	nsSOAP11 = "http://schemas.xmlsoap.org/wsdl/soap/"
	nsSOAP12 = "http://schemas.xmlsoap.org/wsdl/soap12/"
	nsXSD    = "http://www.w3.org/2001/XMLSchema"
	maxDepth = 128
)

type qname struct {
	Space string
	Local string
}

type xmlNode struct {
	Name     xml.Name
	Attrs    map[string]string
	NS       map[string]string
	Text     string
	Children []*xmlNode
}

// IsXML reports whether raw begins with an XML document/element marker.
func IsXML(raw []byte) bool {
	trimmed := bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	trimmed = bytes.TrimSpace(trimmed)
	return len(trimmed) > 0 && trimmed[0] == '<'
}

// DetectFormat inspects the root element of an XML payload and returns a
// short format label ("wsdl@1.1", "wsdl@2.0", "xsd@1.0", or "xml").
func DetectFormat(raw []byte) string {
	dec := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})))
	for {
		tok, err := dec.Token()
		if err != nil {
			return "xml"
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch {
		case se.Name.Space == nsWSDL20 || se.Name.Local == "description":
			return "wsdl@2.0"
		case se.Name.Space == nsWSDL11 || se.Name.Local == "definitions":
			return "wsdl@1.1"
		case se.Name.Space == nsXSD && se.Name.Local == "schema":
			return "xsd@1.0"
		default:
			return "xml"
		}
	}
}

func parseXML(raw []byte) (*xmlNode, error) {
	clean := bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	dec := xml.NewDecoder(bytes.NewReader(clean))
	dec.Strict = true

	var stack []*xmlNode
	var root *xmlNode

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse XML: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if len(stack) >= maxDepth {
				return nil, fmt.Errorf("parse XML: exceeded max element depth (%d)", maxDepth)
			}
			var parentNS map[string]string
			if len(stack) > 0 {
				parentNS = stack[len(stack)-1].NS
			}
			nsMap := cloneNS(parentNS)
			attrs := make(map[string]string, len(t.Attr))
			for _, a := range t.Attr {
				if a.Name.Space == "xmlns" {
					nsMap[a.Name.Local] = a.Value
					continue
				}
				if a.Name.Space == "" && a.Name.Local == "xmlns" {
					nsMap[""] = a.Value
					continue
				}
				if a.Name.Space == "" {
					attrs[a.Name.Local] = a.Value
				} else if _, exists := attrs[a.Name.Local]; !exists {
					attrs[a.Name.Local] = a.Value
				}
			}
			node := &xmlNode{
				Name:  t.Name,
				Attrs: attrs,
				NS:    nsMap,
			}
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				parent.Children = append(parent.Children, node)
			} else {
				root = node
			}
			stack = append(stack, node)
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].Text += string(t)
			}
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if root == nil {
		return nil, fmt.Errorf("parse XML: empty document")
	}
	return root, nil
}

func cloneNS(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func (n *xmlNode) attr(name string) string {
	if n == nil {
		return ""
	}
	return strings.TrimSpace(n.Attrs[name])
}

func (n *xmlNode) children(space, local string) []*xmlNode {
	if n == nil {
		return nil
	}
	var out []*xmlNode
	for _, c := range n.Children {
		if c.Name.Local != local {
			continue
		}
		if space != "" && c.Name.Space != space {
			continue
		}
		out = append(out, c)
	}
	return out
}

func (n *xmlNode) firstChild(space, local string) *xmlNode {
	for _, c := range n.Children {
		if c.Name.Local == local && (space == "" || c.Name.Space == space) {
			return c
		}
	}
	return nil
}

func (n *xmlNode) resolveQName(raw, fallbackNS string) qname {
	s := strings.TrimSpace(raw)
	if s == "" {
		return qname{}
	}
	if pfx, local, ok := strings.Cut(s, ":"); ok {
		if ns, ok := n.NS[pfx]; ok {
			return qname{Space: ns, Local: local}
		}
		return qname{Space: pfx, Local: local}
	}
	if defNS, ok := n.NS[""]; ok && defNS != "" {
		return qname{Space: defNS, Local: s}
	}
	return qname{Space: fallbackNS, Local: s}
}

func (n *xmlNode) documentation() string {
	if n == nil {
		return ""
	}
	var parts []string
	for _, c := range n.Children {
		switch c.Name.Local {
		case "documentation":
			if t := strings.TrimSpace(c.Text); t != "" {
				parts = append(parts, t)
			}
		case "annotation":
			for _, doc := range c.children("", "documentation") {
				if t := strings.TrimSpace(doc.Text); t != "" {
					parts = append(parts, t)
				}
			}
		}
	}
	return strings.Join(parts, "\n")
}
