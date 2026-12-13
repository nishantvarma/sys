// sure is whether the loss warning names is meant: whether the key before
// said it, so that the same key again takes it, as acme's Del does. Else it
// says it, and another key takes it back (loop). The warning names what goes,
// so a wake that moves the cursor between the two keys warns anew.
func (m *fm) sure(warning string) bool {
	if m.armed == warning {
		return true
	}
	m.armed = warning
	m.flash(warning)
	return false
}
