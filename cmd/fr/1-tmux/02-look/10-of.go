// of is whether tmux has a pane as that of a run.
func (p *pane) of(r desk.Run) bool { return p.name == r.Path() }
