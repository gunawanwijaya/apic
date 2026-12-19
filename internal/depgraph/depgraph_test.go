package depgraph

import "testing"

func TestFailureOnlySubgraphAndCycles(t *testing.T) {
	b := New()
	if b.HasMissing() || b.Build() != nil {
		t.Fatal("expected nil report on empty builder")
	}

	refID := b.AddMissingRef("Common.xsd", "not found")
	b.Register(SchemaID("A"), KindSchema, "A")
	b.Register(SchemaID("B"), KindSchema, "B")
	b.Register(SchemaID("Healthy"), KindSchema, "Healthy")
	b.Register(OpID("POST /P/Create"), KindOperation, "Create")
	b.Register(OpID("POST /P/Ping"), KindOperation, "Ping")

	// Blocked chain with cycle: A <-> B -> Common.xsd, Create -> A, A -> Healthy
	b.AddDep(SchemaID("A"), refID)
	b.AddDep(SchemaID("B"), SchemaID("A"))
	b.AddDep(SchemaID("A"), SchemaID("B"))
	b.AddDep(SchemaID("A"), SchemaID("Healthy"))
	b.AddDep(OpID("POST /P/Create"), SchemaID("A"))
	b.AddDep(OpID("POST /P/Ping"), SchemaID("Healthy"))
	// Self-edge and empty edge ignored
	b.AddDep(SchemaID("A"), SchemaID("A"))
	b.AddDep("", refID)

	rep := b.Build()
	if rep == nil || !rep.Partial {
		t.Fatalf("expected partial report, got %+v", rep)
	}
	if len(rep.Missing) != 1 || rep.Missing[0] != "Common.xsd" {
		t.Fatalf("unexpected missing list: %v", rep.Missing)
	}
	if !b.IsBlocked(SchemaID("A")) || !b.IsBlocked(SchemaID("B")) || !b.IsBlocked(OpID("POST /P/Create")) {
		t.Fatal("expected A, B, and Create to be blocked")
	}
	if b.IsBlocked(SchemaID("Healthy")) || b.IsBlocked(OpID("POST /P/Ping")) {
		t.Fatal("healthy nodes must not be marked blocked")
	}
	// Failure-only subgraph must contain only 4 nodes (ref, A, B, Create)
	if len(rep.Nodes) != 4 {
		t.Fatalf("expected 4 failed/blocked nodes, got %+v", rep.Nodes)
	}
	for _, n := range rep.Nodes {
		if n.ID == SchemaID("Healthy") || n.ID == OpID("POST /P/Ping") {
			t.Fatalf("healthy node leaked into failure subgraph: %+v", n)
		}
	}
	// Edge A -> Healthy must be excluded because Healthy is not blocked
	for _, e := range rep.Edges {
		if e.To == SchemaID("Healthy") {
			t.Fatalf("edge to healthy node leaked into failure subgraph: %+v", e)
		}
	}
	if SymbolID("x") != "sym:x" {
		t.Fatal("unexpected SymbolID")
	}
}
