// readerOf is the reader for the thing's kind: a note's, the first, for a
// note (outline.Noted); else a program's, by its name's suffix; and for a
// kind none reads, a script among them, the fallback, and false.
func readerOf(th thing) (reader, bool) {
	if outline.Noted(th.note, th.text) {
		return readers[0], true
	}
	suffix := filepath.Ext(th.note)
	for _, r := range readers[1:] {
		if r.suffix == suffix {
			return r, true
		}
	}
	return fallback, false
}
