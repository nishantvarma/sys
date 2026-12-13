// Suspend hands the terminal back to a foreground child; Resume reclaims it.
// The alt screen stays on, so the child's output does not land on the
// primary buffer, where it would outlast the program. The modes stop while
// the child has the terminal: a child that never asked for CSI I must not be
// sent one.
func (t *Term) Suspend() {
	t.give()
	t.Write(Clear)
	t.Flush()
	term.Restore(t.fd, t.state)
}
