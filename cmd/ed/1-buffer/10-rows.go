// rows, last, line and lineLen are the whole read side. Code outside this
// folder reads lines only through them.
func (b *buffer) rows() int { return len(b.lines) }
