// talks is whether a text for a pane is a line to its program: one that a
// sentence started, t % python3 say, and that fills no screen, as vi does.
func (p *pane) talks() bool { return p.sentence() && !p.fills }
