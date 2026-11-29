// file is the parts of the file at p, as the reader for its kind reads
// them, its text ed's while ed holds it unsaved (see), and what it reads
// of the disk paid for from what is left of the megabyte. It has none when
// no reader knows its kind, by its name, or by a #! once read, or when its
// reader is a program, too slow to run for every file of a folder; when it
// is no note (outline.File), a file too big for one never read, so that a
// program built beside its source stops nothing; and once the megabyte is
// spent, which stops the read, why saying where.
func (s *listing) file(p string) []*outline.Node {
	if r, known := readerOf(thing{note: p}); !known || r.program {
		return nil
	}
	text := s.th.text
	if p != s.th.note {
		fi, err := os.Stat(p)
		if err != nil || fi.Size() > outline.Big {
			return nil
		}
		if s.left -= fi.Size(); s.left < 0 {
			s.why = fmt.Errorf("over a megabyte, read to %s", p)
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
