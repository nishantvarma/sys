// lands is where motion m takes the cursor, and false where it is there
// already, for m found nothing: the selection then stays as it is, and a
// replay ends (halt).
func (e *editor) lands(m func(*buffer, pos) pos) (pos, bool) {
	h := e.head()
	p := m(e.b, h)
	if p == h {
		e.halt("")
	}
	return p, p != h
}
