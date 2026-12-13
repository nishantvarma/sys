// readerOf is the reader for th's kind. For a kind none reads, a script among
// them, it is the fallback, and false.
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
