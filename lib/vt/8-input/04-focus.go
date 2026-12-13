// Focus says the host gave the terminal the eye, or took it, to a program
// that asked to know, as st's focus does.
func (t *Term) Focus(in bool) {
	switch {
	case t.mode&modefocus == 0:
	case in:
		t.send([]byte("\033[I"), false)
	default:
		t.send([]byte("\033[O"), false)
	}
}
