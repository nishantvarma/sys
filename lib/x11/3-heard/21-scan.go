// scan takes in the windows that are there already, and those that were
// iconified, by their numbers, which is the order that they were made in. Then
// it shows ours, under any that is not asked about, and says its size.
func (x *window) scan() {
	var root, in C.Window
	var all *C.Window
	var n C.uint
	C.XQueryTree(x.d, x.root, &root, &in, &all, &n)
	there := slices.Clone(unsafe.Slice(all, n))
	slices.Sort(there)
	C.XFree(unsafe.Pointer(all))
	for _, w := range there {
		var is C.XWindowAttributes
		C.XGetWindowAttributes(x.d, w, &is)
		state := append(read[C.long](x, w, "WM_STATE", 32), 0)
		away := is.map_state == C.IsUnmapped &&
			state[0] == C.IconicState
		if away || is.map_state == C.IsViewable {
			x.comes(w, away)
		}
	}
	C.XLowerWindow(x.d, x.w)
	C.XMapWindow(x.d, x.w)
	x.keys.Lock()
	x.focus() // till Keys says, for X had it where the pointer is
	x.keys.Unlock()
	size := x.size
	x.events <- win.Event{Size: &size}
}
