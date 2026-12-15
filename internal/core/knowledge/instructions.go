package knowledge

import (
	"errors"
	"slices"
	"sort"
	"strings"
)

var (
	ErrInstructionConflict     = errors.New("instruction_conflict")
	ErrInstructionsUnavailable = errors.New("unavailable")
)

// Instruction is a trusted Hub publication. Never construct one by
// interpreting a Memory document, search hit or client-supplied scope.
type Instruction struct {
	ID, Version, Text, Scope, ProjectID, SpaceID, RepositoryID, ComponentID string
	// Rule and Value are optional structured decisions from the publisher.
	// Do not guess whether two prose paragraphs contradict each other.
	Rule, Value string
}

type InstructionTarget struct {
	ProjectID, RepositoryID, ComponentID string
}

var precedence = map[string]int{"global": 0, "space": 1, "project": 2, "repository": 3, "component": 4}

// ResolveInstructions accepts only publications after Hub policy exceptions.
// Evidence preferences and includes deliberately do not participate.
func (r *Registry) ResolveInstructions(target InstructionTarget, published []Instruction) ([]Instruction, error) {
	p, ok := r.Projects[target.ProjectID]
	if !ok {
		return nil, ErrInstructionsUnavailable
	}
	out := []Instruction{}
	seen := map[string]Instruction{}
	rules := map[string]string{}
	projectFound := false
	for _, in := range published {
		switch in.Scope {
		case "global":
			if in.ProjectID != "" || in.SpaceID != "" {
				return nil, ErrInstructionsUnavailable
			}
		case "space":
			if in.ProjectID != "" || in.SpaceID == "" {
				return nil, ErrInstructionsUnavailable
			}
			if !slices.Contains(p.Spaces, in.SpaceID) {
				continue
			}
		case "project", "repository", "component":
			if in.ProjectID == "" || in.SpaceID != "" {
				return nil, ErrInstructionsUnavailable
			}
			if in.ProjectID != target.ProjectID {
				continue
			}
			if in.Scope == "repository" && in.RepositoryID != target.RepositoryID {
				continue
			}
			if in.Scope == "component" && in.ComponentID != target.ComponentID {
				continue
			}
			projectFound = projectFound || in.Scope == "project"
		default:
			return nil, ErrInstructionsUnavailable
		}
		if (in.Scope == "component") != (in.ComponentID != "") || (in.Scope == "repository") != (in.RepositoryID != "") || strings.TrimSpace(in.ID) == "" || strings.TrimSpace(in.Version) == "" || strings.TrimSpace(in.Text) == "" {
			return nil, ErrInstructionsUnavailable
		}
		if old, found := seen[in.ID]; found {
			if old != in {
				return nil, ErrInstructionConflict
			}
			continue
		}
		if in.Rule != "" {
			if v, found := rules[in.Rule]; found && v != in.Value {
				return nil, ErrInstructionConflict
			}
			rules[in.Rule] = in.Value
		}
		seen[in.ID] = in
		out = append(out, in)
	}
	if !projectFound {
		return nil, ErrInstructionsUnavailable
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Scope != b.Scope {
			return precedence[a.Scope] < precedence[b.Scope]
		}
		if a.SpaceID != b.SpaceID {
			return a.SpaceID < b.SpaceID
		}
		return a.ID < b.ID
	})
	return out, nil
}
