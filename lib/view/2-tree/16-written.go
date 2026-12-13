// written is whether a kind is set as written: a diff's line, or a line of a
// text no reader knows. Its spaces are kept and it is cut at the view's edge,
// never filled nor wrapped.
func written(kind string) bool {
	switch kind {
	case "add", "del", "same", "meta", "line":
		return true
	}
	return false
}
