// turn is Tab: on a desk it shows what the group showed before.
func (e *editor) turn() {
	if e.name == "" {
		e.msg = "only on a desk"
		return
	}
	tree.Start(state.Fr(e.name, "show", "-"))
}
