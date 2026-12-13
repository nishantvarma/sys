// ReadKey blocks for the next keystroke; false means the terminal is
// gone. A resize or a Wake comes as KResize. A sequence that arrives in
// pieces is held until it is whole, or until holdMs passes with nothing
// more (flushRest).
func (t *Term) ReadKey() (Key, bool) {
	for len(t.queue) == 0 {
		ms := -1
		if len(t.rest) > 0 {
			ms = holdMs
		}
		resize, quiet, ok := t.waitInput(ms)
		if !ok {
			return Key{}, false
		}
		if resize {
			return Key{Name: KResize}, true
		}
		if quiet {
			t.flushRest()
			continue
		}
		// Big enough that a paste is a few reads, not a hundred.
		var buf [4096]byte
		n, err := os.Stdin.Read(buf[:])
		if n > 0 {
			data := make([]byte, len(t.rest)+n)
			copy(data, t.rest)
			copy(data[len(t.rest):], buf[:n])
			keys, rest := parseKeys(data, t.backH)
			t.rest, t.queue = rest, append(t.queue, keys...)
		}
		if err != nil && len(t.queue) == 0 {
			// A read with both data and an error delivers the
			// keys first.
			return Key{}, false
		}
	}
	k := t.queue[0]
	t.queue = t.queue[1:]
	return k, true
}
