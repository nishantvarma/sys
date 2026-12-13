// mean makes at this, for the lens and, where it follows cur, for every tool.
func (l *lensing) mean(at string) {
	if at == l.at {
		return
	}
	if !l.follows || state.Write(l.curf, at) == nil {
		l.at, l.said, l.row = at, at, ""
	}
}
