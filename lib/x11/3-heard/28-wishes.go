// wishes is a window that asks for a size or a place. One that has not come
// yet has it, for the event holds all that X asks for a change, as that has
// it. Any other has what its slot has, and is told so (fit); but the size that
// a dialog or a splash asks for is news, for it may have that.
func (x *window) wishes(e *C.XConfigureRequestEvent) {
	if e.parent != x.root {
		x.fit(e.parent)
		is := x.said[e.window]
		is.Size = image.Pt(int(e.width), int(e.height))
		if (is.For != 0 || is.Splash) && is != x.said[e.window] {
			x.said[e.window] = is
			x.events <- win.Event{Filled: &win.Filled{
				Slot: int(e.window), Now: true, By: &is}}
		}
		return
	}
	C.XConfigureWindow(x.d, e.window, C.uint(e.value_mask),
		(*C.XWindowChanges)(unsafe.Pointer(&e.x)))
}
