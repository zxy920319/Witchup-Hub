package knowledge

import "slices"

// Access is request-local. The project is supplied by the verified grant.
// Permit is the independent, server-side origin check. Registry links alone
// never authorize reads, including explicit single-document references.
type Access struct {
	ProjectID string
	Shared    bool
	Permit    func(Document) bool
}

func (r *Registry) Visible(a Access, d Document) bool {
	p, ok := r.Projects[a.ProjectID]
	if !ok || a.Permit == nil || d.ID == "" {
		return false
	}
	included := a.Shared && !d.Free && d.Type != "change" && slices.Contains(p.Includes, d.ID)
	switch d.Scope {
	case "global":
		if !a.Shared || d.ProjectID != "" || d.SpaceID != "" {
			return false
		}
	case "space":
		if !a.Shared || d.ProjectID != "" || r.Spaces[d.SpaceID].ID == "" || (!included && !slices.Contains(p.Spaces, d.SpaceID)) {
			return false
		}
	case "project", "repository", "component":
		owner, exists := r.Projects[d.ProjectID]
		if !exists || d.SpaceID != "" || (!included && d.ProjectID != a.ProjectID) {
			return false
		}
		if d.Scope == "repository" && !slices.ContainsFunc(owner.Repositories, func(b Repository) bool { return b.ID != "" && b.ID == d.RepositoryID }) {
			return false
		}
	default:
		return false
	}
	if (d.Scope == "component") != (d.ComponentID != "") || (d.Scope == "repository") != (d.RepositoryID != "") {
		return false
	}
	return a.Permit(d)
}
