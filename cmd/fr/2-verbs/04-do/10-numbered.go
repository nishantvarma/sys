// numbered is the path of the name that has a number on the border of a pane,
// which is of the text as it was shown last, or what was said, if none has.
func (h *host) numbered(at *pane, said string) string {
	g := h.was.Top(desk.From(at.name, ""))
	for path, n := range numbers(h.was, g) {
		if strconv.Itoa(n) == said { // its group may have another name
			return "%" + at.in +
				strings.TrimPrefix(path, g.Line.Name)
		}
	}
	return said
}
