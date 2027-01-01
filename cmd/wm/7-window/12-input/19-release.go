// release has X go on after the key or the press that was heard last, once the
// keys are where they are to be (listen). With pass the program that it was
// for has it first.
func (v *window) release(pass bool) {
	v.listen()
	v.w.Heard(v.heard, pass)
}
