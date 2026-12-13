// strsequence starts a string, st's tstrsequence: a DCS, an APC, a PM or
// an OSC, by its letter or its C1 code, or a k, the old title. Its runes
// are taken up to its end (put), and what it says is ignored (strhandle).
func (t *Term) strsequence() {
	t.esc |= escstr
}
