// fit gives each window that shows in a slot all of it. X says nothing of one
// that has that already, so this ends, unless a program insists on its own
// size. Only the listener does so, in the order that X says things, so the
// last size that it gives is the one that the slot has. One that came by
// itself is told where that is on the screen (ICCCM), so that its menus open
// there.
func (x *window) fit(slot C.Window) {
	at := x.at[slot].Add(x.from)
	wide, high := at.Dx(), at.Dy()
	for _, w := range x.others[slot] {
		C.XMoveResizeWindow(x.d, w, 0, 0, C.uint(wide), C.uint(high))
		if _, came := x.said[w]; came {
			var e C.XEvent
			*(*C.XConfigureEvent)(unsafe.Pointer(&e)) =
				C.XConfigureEvent{_type: C.ConfigureNotify,
					event: w, window: w,
					x: C.int(at.Min.X), y: C.int(at.Min.Y),
					width:  C.int(wide),
					height: C.int(high)}
			C.XSendEvent(x.d, w, C.False, C.StructureNotifyMask,
				&e)
		}
	}
}
