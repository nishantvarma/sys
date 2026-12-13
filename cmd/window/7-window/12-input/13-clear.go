// clear empties the panel's terminal (vt.Clear), and its mark goes with it. A
// program there has none.
func (v *window) clear() {
	if p := v.s.panes[v.s.panel]; p.term != nil {
		p.mark = nil
		p.term.Clear()
	}
}
