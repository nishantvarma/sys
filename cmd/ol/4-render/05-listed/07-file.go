// file is the parts of the file at p, read by the reader for its kind, its
// text ed's while ed holds it unsaved. A file too big to be a note is skipped
// unread and unpaid, so that a program built beside its source does not stop
// the read. It has no parts when it is no note (outline.File), when a #! line
// says no reader knows its kind, or once the megabyte is spent.
func (s *listing) file(p string) []*outline.Node {
	text := s.th.text
	if p != s.th.note {
		fi, err := os.Stat(p)
		if err != nil || fi.Size() > outline.Big {
			return nil
		}
		if !s.pay(fi.Size(), p) {
			return nil
		}
		if text, err = outline.File(p); err != nil {
			return nil
		}
	}
	r, known := readerOf(thing{note: p, text: text})
	if !known {
		return nil
	}
	kids, _ := r.read(bytes.NewReader(text), p)
	return kids
}
