// inner is rng without the space at its two ends, line breaks too, or all of
// rng where it holds nothing else.
func (e *editor) inner() (pos, pos) {
	a, c := e.rng()
	in, out := a, c
	for in != out && classAt(e.b, out) == tty.Blank {
		out = back(e.b, out)
	}
	for in != out && classAt(e.b, in) == tty.Blank {
		in = fwd(e.b, in)
	}
	if classAt(e.b, in) == tty.Blank {
		return a, c
	}
	return in, out
}
