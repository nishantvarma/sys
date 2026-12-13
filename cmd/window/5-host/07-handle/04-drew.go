// drew puts in p what its program drew (outline.Draw), and marks the rows that
// changed. A console in front of it goes behind again (lower).
func (s *fr) drew(p *pane, d *outline.Draw) {
	now := d.Onto(p.tree)
	if ids := changed(p.tree, now); len(ids) > 0 {
		p.changed, p.since = ids, time.Now()
	}
	p.tree, p.status, p.state = now, d.Status, d.State
	p.acting = false
	if p.term != nil && p.term == p.cons {
		s.lower(p)
	}
	p.layout()
}
