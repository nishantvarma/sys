// scrolled is lines from the one the view has scrolled to, as many as fit in
// room, the last a count of those below. It works on a copy, so putting the
// count in a line's place leaves the lines given as they were.
func (v *Term) scrolled(lines []line, w, room int) []line {
	v.top = max(0, min(v.top, len(lines)-room))
	vis := append([]line(nil),
		lines[v.top:min(len(lines), v.top+room)]...)
	below := len(lines) - v.top - len(vis)
	if below > 0 && len(vis) > 0 {
		vis, below = vis[:len(vis)-1], below+1
	}
	if below > 0 {
		vis = append(vis, more(below, w))
	}
	return vis
}
