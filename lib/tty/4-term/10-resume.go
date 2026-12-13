// Resume takes the terminal back from a child (Suspend), and has the next
// frame written whole.
func (t *Term) Resume() {
	term.MakeRaw(t.fd)
	t.queue, t.rest = nil, nil
	t.forget()
	t.take()
}
