// Copy keeps text for the programs that ask for it (give), as X does not.
func (x *window) Copy(sel, text string) {
	a := x.atom(strings.ToUpper(sel))
	x.copied.Store(a, text)
	C.XSetSelectionOwner(x.d, a, x.w, C.CurrentTime)
	C.XFlush(x.d)
}
