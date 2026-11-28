package openapi

import (
	"fmt"
	"sort"
	"strings"
)

type ChangeKind string

const (
	ChangeAdded    ChangeKind = "added"
	ChangeRemoved  ChangeKind = "removed"
	ChangeModified ChangeKind = "modified"
)

type Change struct {
	Kind     ChangeKind `json:"kind"`
	Breaking bool       `json:"breaking"`
	Scope    string     `json:"scope"`
	Target   string     `json:"target"`
	Detail   string     `json:"detail"`
}

type DiffReport struct {
	OldVersion string   `json:"oldVersion,omitempty"`
	NewVersion string   `json:"newVersion,omitempty"`
	Changes    []Change `json:"changes,omitempty"`
}

func (r DiffReport) BreakingCount() int {
	n := 0
	for _, c := range r.Changes {
		if c.Breaking {
			n++
		}
	}
	return n
}

func (r DiffReport) HasBreaking() bool {
	return r.BreakingCount() > 0
}

func (r DiffReport) String() string {
	var b strings.Builder
	if r.OldVersion != "" || r.NewVersion != "" {
		fmt.Fprintf(&b, "OpenAPI diff (%s -> %s)\n", r.OldVersion, r.NewVersion)
	}
	if len(r.Changes) == 0 {
		b.WriteString("No API changes detected.\n")
		return b.String()
	}

	var breaking, nonBreaking []Change
	for _, c := range r.Changes {
		if c.Breaking {
			breaking = append(breaking, c)
		} else {
			nonBreaking = append(nonBreaking, c)
		}
	}

	if len(breaking) > 0 {
		fmt.Fprintf(&b, "\nBreaking changes (%d):\n", len(breaking))
		for _, c := range breaking {
			fmt.Fprintf(&b, "  ! [%s] %s %s: %s\n", c.Kind, c.Scope, c.Target, c.Detail)
		}
	}
	if len(nonBreaking) > 0 {
		fmt.Fprintf(&b, "\nNon-breaking changes (%d):\n", len(nonBreaking))
		for _, c := range nonBreaking {
			prefix := "+"
			if c.Kind == ChangeModified {
				prefix = "~"
			}
			fmt.Fprintf(&b, "  %s [%s] %s %s: %s\n", prefix, c.Kind, c.Scope, c.Target, c.Detail)
		}
	}
	return b.String()
}

// Diff computes a deterministic semantic diff between two OpenAPI documents.
func Diff(oldDoc, newDoc *Document) DiffReport {
	var rep DiffReport
	if oldDoc != nil {
		rep.OldVersion = oldDoc.Info.Version
	}
	if newDoc != nil {
		rep.NewVersion = newDoc.Info.Version
	}
	if oldDoc == nil || newDoc == nil {
		return rep
	}

	var changes []Change
	diffOperations(oldDoc, newDoc, &changes)
	diffWebhooks(oldDoc, newDoc, &changes)
	diffSchemas(oldDoc, newDoc, &changes)
	diffSecuritySchemes(oldDoc, newDoc, &changes)

	sort.Slice(changes, func(i, j int) bool {
		if changes[i].Breaking != changes[j].Breaking {
			return changes[i].Breaking
		}
		if changes[i].Scope != changes[j].Scope {
			return changes[i].Scope < changes[j].Scope
		}
		if changes[i].Target != changes[j].Target {
			return changes[i].Target < changes[j].Target
		}
		if changes[i].Kind != changes[j].Kind {
			return changes[i].Kind < changes[j].Kind
		}
		return changes[i].Detail < changes[j].Detail
	})
	rep.Changes = changes
	return rep
}
