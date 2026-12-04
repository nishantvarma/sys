// read reads what is named and not read yet, in the order it was named: a
// folder's entries, which wait at the end in turn, or a file's parts. So
// the tree is read level by level, as a map shows more at each zoom, and
// wherever the megabyte runs out, each level above it is whole; what is
// left then waits, and says so. What a reader reads as an entry's title is
// a part like the rest: a paragraph, which an outline says beside the
// entry, or a section when parts are under it.
func (s *listing) read() {
	for len(s.next) > 0 && s.why == nil {
		e := s.next[0]
		if e.n.Kind == "dir" {
			s.folder(e.n, e.n.ID, e.up)
		} else {
			e.n.Kids = s.file(e.n.ID)
		}
		if k := e.n.Kids; len(k) > 0 && k[0].Kind == "title" {
			k[0].Kind = "para"
			if len(k[0].Kids) > 0 {
				k[0].Kind = "section"
			}
		}
		if s.why == nil {
			s.next = s.next[1:]
		}
	}
	for _, e := range s.next {
		e.n.Kind = "waits"
	}
}
