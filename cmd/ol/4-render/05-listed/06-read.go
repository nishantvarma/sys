// read reads the entries named and not read yet, in the order they were named,
// so the tree is read level by level: wherever the megabyte runs out, each
// level above is whole, and what is left is marked waits. The title a reader
// reads of an entry becomes a part like the rest: a paragraph, or a section
// when parts are under it.
func (s *listing) read() {
	for len(s.next) > 0 && s.why == nil {
		e := s.next[0]
		if e.n.Kind == "folder" {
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
