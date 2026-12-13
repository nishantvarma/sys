// Paste asks the program that holds sel to put its text on the window, as a
// property of the selection's own name, which take reads.
func (x *window) Paste(sel string) {
	a := x.atom(strings.ToUpper(sel))
	C.XConvertSelection(x.d, a, x.atom("UTF8_STRING"), a, x.w,
		C.CurrentTime)
	C.XFlush(x.d)
}
