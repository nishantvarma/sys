// Resume takes the terminal back from a child (Suspend), and has the next
// frame written whole.
func (t *Term) Resume() {
	term.MakeRaw(t.fd)
	t.queue, t.rest = nil, nil
	t.Forget()
	t.Write(AltOn + Civis + Home + Clear)
	if t.focus {
		t.Write(FocusOn)
	}
	if t.mouse {
		t.Write(MouseOn)
	}
	if t.paste {
		t.Write(PasteOn)
	}
	t.Flush()
}
