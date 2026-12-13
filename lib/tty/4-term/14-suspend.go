// Suspend hands the terminal back to a foreground child; Resume reclaims it.
// The alt screen stays on, so the child's output does not land on the
// primary buffer, where it would outlast the program. Focus and mouse
// reporting and fenced pastes stop while the child has the terminal: a child
// that never asked for CSI I must not be sent one.
func (t *Term) Suspend() {
	if t.focus {
		t.Write(FocusOff)
	}
	if t.mouse {
		t.Write(MouseOff)
	}
	if t.paste {
		t.Write(PasteOff)
	}
	t.Write(Cnorm + Home + Clear)
	t.Flush()
	term.Restore(t.fd, t.state)
}
