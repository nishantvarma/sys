// mean makes at this, for the lens and, where it follows cur, for every tool,
// unless the lens is on it, and its cursor on no line of it.
func (l *lensing) mean(at string) {
	if at == l.at && at == l.here() {
		return
	}
	if !l.follows || state.Write(l.curf, at) == nil {
		l.at, l.said, l.row = at, at, ""
	}
}
