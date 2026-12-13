// strings is each line as the file holds it (raw).
func (b *buffer) strings() []string {
	out := make([]string, b.rows())
	for i, ln := range b.lines {
		out[i] = raw(ln)
	}
	return out
}
