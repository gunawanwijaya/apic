// Package depgraph tracks unresolved external references and computes a
// deterministic, failure-only dependency subgraph for opt-in partial compilation.
package depgraph

import (
	"errors"
	"sort"
)

// ErrPending signals that an external ref has not yet been attempted by a
// coroutine host (such as WASM need/resume) and must abort the current pass
// immediately even when partial mode is enabled.
var ErrPending = errors.New("external ref pending host resolution")

const (
	KindRef       = "ref"
	KindSymbol    = "symbol"
	KindSchema    = "schema"
	KindOperation = "operation"

	StatusMissing = "missing"
	StatusBlocked = "blocked"
)

// Node represents a single failed or blocked entity in the dependency graph.
type Node struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Label  string `json:"label"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

// Edge represents a directed dependency (From depends on To).
type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Report contains strictly the failed/blocked subgraph produced in partial mode.
type Report struct {
	Partial bool     `json:"partial"`
	Missing []string `json:"missing,omitempty"`
	Nodes   []Node   `json:"nodes,omitempty"`
	Edges   []Edge   `json:"edges,omitempty"`
}

// Builder accumulates symbols, dependency edges, and missing roots, then
// computes the transitive failure-only subgraph via Build.
type Builder struct {
	meta        map[string]Node
	missingRefs map[string]string
	missingIDs  map[string]string
	edges       map[Edge]bool
	revAdj      map[string][]string
	blocked     map[string]bool
}

// New creates an empty dependency graph builder.
func New() *Builder {
	return &Builder{
		meta:        make(map[string]Node),
		missingRefs: make(map[string]string),
		missingIDs:  make(map[string]string),
		edges:       make(map[Edge]bool),
		revAdj:      make(map[string][]string),
	}
}

// RefID returns the canonical node ID for an external ref/import target.
func RefID(target string) string { return "ref:" + target }

// SchemaID returns the canonical node ID for a named component schema.
func SchemaID(name string) string { return "schema:" + name }

// OpID returns the canonical node ID for an HTTP/SOAP operation.
func OpID(key string) string { return "op:" + key }

// SymbolID returns the canonical node ID for an unresolved type/message symbol.
func SymbolID(sym string) string { return "sym:" + sym }

// Register records metadata for a node without marking it failed.
func (b *Builder) Register(id, kind, label string) {
	if id == "" {
		return
	}
	if cur, ok := b.meta[id]; ok {
		if cur.Kind == "" {
			cur.Kind = kind
		}
		if cur.Label == "" {
			cur.Label = label
		}
		b.meta[id] = cur
		return
	}
	b.meta[id] = Node{ID: id, Kind: kind, Label: label}
}

// AddMissingRef records an external ref/import target that failed to resolve.
func (b *Builder) AddMissingRef(target, reason string) string {
	id := RefID(target)
	if _, exists := b.missingRefs[target]; !exists {
		b.missingRefs[target] = reason
	}
	b.MarkMissing(id, KindRef, target, reason)
	return id
}

// MarkMissing marks an arbitrary node as an initial missing root.
func (b *Builder) MarkMissing(id, kind, label, reason string) {
	b.Register(id, kind, label)
	if _, exists := b.missingIDs[id]; !exists {
		b.missingIDs[id] = reason
	}
	n := b.meta[id]
	n.Status = StatusMissing
	if n.Reason == "" {
		n.Reason = reason
	}
	b.meta[id] = n
}

// AddDep records that fromID depends on toID.
func (b *Builder) AddDep(fromID, toID string) {
	if fromID == "" || toID == "" || fromID == toID {
		return
	}
	e := Edge{From: fromID, To: toID}
	if b.edges[e] {
		return
	}
	b.edges[e] = true
	b.revAdj[toID] = append(b.revAdj[toID], fromID)
}

// HasMissing reports whether any missing roots have been recorded.
func (b *Builder) HasMissing() bool {
	return len(b.missingIDs) > 0
}

// IsBlocked reports whether id is missing or transitively blocked after Build.
func (b *Builder) IsBlocked(id string) bool {
	return b.blocked[id]
}

// Build propagates taint backwards from all missing roots and returns a
// deterministic failure-only Report, or nil when no failures exist.
func (b *Builder) Build() *Report {
	b.blocked = make(map[string]bool)
	if len(b.missingIDs) == 0 {
		return nil
	}

	queue := make([]string, 0, len(b.missingIDs))
	for id := range b.missingIDs {
		b.blocked[id] = true
		queue = append(queue, id)
	}
	sort.Strings(queue)

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		deps := append([]string(nil), b.revAdj[curr]...)
		sort.Strings(deps)
		for _, parent := range deps {
			if b.blocked[parent] {
				continue
			}
			b.blocked[parent] = true
			queue = append(queue, parent)
		}
	}

	missing := make([]string, 0, len(b.missingRefs))
	for target := range b.missingRefs {
		missing = append(missing, target)
	}
	sort.Strings(missing)

	nodes := make([]Node, 0, len(b.blocked))
	for id := range b.blocked {
		n, ok := b.meta[id]
		if !ok {
			n = Node{ID: id, Kind: KindSymbol, Label: id}
		}
		if reason, isMissing := b.missingIDs[id]; isMissing {
			n.Status = StatusMissing
			n.Reason = reason
		} else {
			n.Status = StatusBlocked
			n.Reason = ""
		}
		nodes = append(nodes, n)
	}
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].ID < nodes[j].ID
	})

	var edges []Edge
	for e := range b.edges {
		if b.blocked[e.From] && b.blocked[e.To] {
			edges = append(edges, e)
		}
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		return edges[i].To < edges[j].To
	})

	return &Report{
		Partial: true,
		Missing: missing,
		Nodes:   nodes,
		Edges:   edges,
	}
}
