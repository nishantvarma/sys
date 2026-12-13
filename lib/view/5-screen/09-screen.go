func (v *Term) screen(word string, w, h int) ([]line, line) {
	bottom := line{ink: v.foot(word, w)}
	if v.last == nil {
		return nil, bottom
	}
	top, foot := v.chrome(h)
	room := max(0, h-top-foot)
	lines := []line{v.head(w)}
	if top > 1 {
		lines = append(lines, rule(w), blank(w))
	}
	var body []line
	if v.isPicture() {
		body = v.pictured(w, room)
	} else {
		body = v.listed(w, room)
	}
	for len(body) < room {
		body = append(body, blank(w))
	}
	lines = append(lines, body[:room]...)
	if foot > 1 {
		lines = append(lines, blank(w))
	}
	return lines, bottom
}
