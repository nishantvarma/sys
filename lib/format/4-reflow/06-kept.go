// kept is whether a stretch keeps its breaks, because its reader reads more
// than its text by them. In markdown it does when a line of it is more than
// words (meant), and when it stands four columns in, as code may. A paragraph
// does when it is indented in a comment, whose mark is mark, for go doc reads
// it as code; and when its last line has a block indented under it with no
// blank line between, for refilling would change how the block is read.
func kept(lines []string, s stretch, mark string, md bool) bool {
	own, in := lines[s.first-1:s.end-1], lineOf(0, lines[s.first-1]).in
	if md && (in >= 4 || slices.ContainsFunc(own, meant.MatchString)) {
		return true
	}
	if s.kind != "para" && s.kind != "title" {
		return false
	}
	if mark != "" && in > 0 {
		return true
	}
	if s.end > len(lines) {
		return false
	}
	next, last := lineOf(0, lines[s.end-1]), lineOf(0, lines[s.end-2])
	return next.text != "" && next.in > last.in
}
