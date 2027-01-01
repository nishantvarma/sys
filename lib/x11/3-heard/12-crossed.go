// crossed is the pointer come onto a slot, as a move there (pointed). It is
// the last that is heard of it till it leaves, where the program there takes
// the mouse. Only a hand that moves is heard, and not a menu that goes, which
// leaves the pointer where it was when that came.
func (x *window) crossed(e *C.XCrossingEvent) {
	was := x.left
	switch {
	case e._type == C.LeaveNotify:
		x.left = *e
	case e.mode != C.NotifyNormal || e.window == was.window &&
		e.x_root == was.x_root && e.y_root == was.y_root:
	default: // it has the parts of a move, but for what is held
		x.pointed((*C.XButtonEvent)(unsafe.Pointer(e)), e.state)
	}
}
