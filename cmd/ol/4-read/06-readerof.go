// readerOf is the reader for th's kind. For a kind none reads, a script among
// them, it is the fallback, and false; a desk's text is no note, and has the
// fallback too, for its lines are its rows.
func readerOf(th thing) (reader, bool) {
	switch {
	case isList(th.note):
		return list, true
	case isDesk(th.note):
		return fallback, true
	case lang.Noted(th.note, th.text):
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
