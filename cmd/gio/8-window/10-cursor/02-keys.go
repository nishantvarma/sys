// keys is whether what is typed now goes to pane p.
func (v *window) keys(p *pane) bool {
	return !v.away && v.s.order[v.s.eye] == p
}
