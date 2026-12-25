package board

import "github.com/zxy920319/WuMode-Hub/internal/core/repository"

// RepositoryTarget resolves the current hierarchy while holding the aggregate
// lock. Compare it to the pinned target again before accepting evidence.
func (p *Project) RepositoryTarget(ticketID string, b repository.Binding) (repository.Target, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	if err := b.Validate(); err != nil {
		return repository.Target{}, err
	}
	if b.ProjectID != p.details.ID {
		return repository.Target{}, ErrInvalidScope
	}
	ticket, ok := p.tickets[ticketID]
	if !ok {
		return repository.Target{}, ErrNotFound
	}
	branches := []string{}
	for id := ticket.ParentID; id != ""; {
		if len(branches) >= len(p.tickets) {
			return repository.Target{}, ErrCycle
		}
		ancestor, ok := p.tickets[id]
		if !ok {
			return repository.Target{}, ErrNotFound
		}
		branches = append(branches, ancestor.WorkBranch)
		id = ancestor.ParentID
	}
	return b.Resolve(branches...)
}
