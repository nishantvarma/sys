// starts has a name run as the desk is poured, in folder dir: out of sight, or
// again in the pane where it ended. It is told as $card the address of its
// group, or where that is none the name under the tag, %1: for a terminal its
// own, and for any other that of pane at, if it is asked from one.
func (h *host) starts(r desk.Run, dir string, at *pane) *pane {
	p, under := h.pane(r), r
	if p == nil {
		p = &pane{run: r, in: h.desk.Top(r).Line.Name}
		h.panes = append(h.panes, p)
	}
	if at != nil && !desk.Terminal(r.Text) {
		under = at.run
	}
	p.starts, p.dir = true, dir
	p.under = cmp.Or(r.Of, "%"+h.desk.Called(under))
	return p
}
