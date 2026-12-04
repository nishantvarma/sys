// file is the parts of the file at p, as the reader for its kind reads
// them, its text ed's while ed holds it unsaved (see), and what it reads
// of the disk paid for (pay). It has none when it is no note
// (outline.File), a file too big for one never read, so that a program
// built beside its source stops nothing; when a #!, once read, says no
// reader knows its kind; and once the megabyte is spent, which stops the
// read, why saying where.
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
