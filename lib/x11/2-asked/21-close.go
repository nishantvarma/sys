// Close asks by ICCCM's message, and no more. One that does not know that has
// said so (win.Other), and to cut it off from X would end its program, with
// what the other windows of that hold.
func (x *window) Close(slot int) {
	x.tell(C.Window(slot), "WM_DELETE_WINDOW")
	C.XFlush(x.d)
}
