// Focus asks the terminal to report focus, so KFocus and KBlur arrive as
// the pane gains and loses it.
func (t *Term) Focus() {
	t.focus = true
	t.Write(FocusOn)
	t.Flush()
}
