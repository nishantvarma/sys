// eyed is the panes as they had the eye, the last first, as far as tmux knows:
// the one that has it, the one before, those in sight, each of which had it
// last in its group, and then the others as they went out of sight (note).
func (h *host) eyed() []*pane {
	ago := func(p *pane) int {
		i := slices.Index(h.unseen, p.pid)
		switch {
		case p.eye:
			return -3
		case p.last:
			return -2
		case !p.seen && i < 0: // it is new
			return len(h.unseen)
		}
		return i
	}
	out := slices.Clone(h.panes)
	slices.SortStableFunc(out, func(a, b *pane) int {
		return ago(a) - ago(b)
	})
	return out
}
