// atom is X's number for a name.
func (x *window) atom(name string) C.Atom {
	s := C.CString(name)
	defer C.free(unsafe.Pointer(s))
	return C.XInternAtom(x.d, s, C.False)
}
