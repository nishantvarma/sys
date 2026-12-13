// relabel asks for p's label (tabBar), the one it has there to edit, unless
// its program asks something. An empty one takes it off.
func (p *pane) relabel() {
	if p.asking || p.one {
		return
	}
	p.ask("label: ", p.label, func(text string, ok bool) {
		if ok {
			p.label = strings.TrimSpace(text)
		}
	})
}
