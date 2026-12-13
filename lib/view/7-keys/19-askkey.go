// AskKey asks prompt where Ask does, and as it does, for one key, which Handle
// hands on. A view with no terminal shows nothing.
func (v *Term) AskKey(prompt string) {
	v.asked = true
	if v.t != nil {
		v.show(v.status)
		v.t.Prompt(printable(prompt), "")
	}
}
