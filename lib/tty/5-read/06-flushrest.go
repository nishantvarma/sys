// flushRest gives up on a block that stopped mid-arrival. A paste is
// delivered short, as only its closing marker is missing; Esc then O is
// the two keys vi means; any other truncated escape is dropped.
func (t *Term) flushRest() {
	b := t.rest
	t.rest = nil
	switch {
	case bytes.HasPrefix(b, []byte(pasteStart)):
		t.queue = append(t.queue, pasteKey(b[len(pasteStart):]))
	case string(b) == "\x1bO":
		t.queue = append(t.queue, Key{Name: KEsc}, Key{Rune: 'O'})
	}
}
