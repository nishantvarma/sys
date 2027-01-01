// fill finds which window takes the keys in a slot now, or none (gives). Of
// several it is the last that takes any.
func (x *window) fill(slot C.Window) {
	takes := C.Window(C.None)
	for _, w := range x.others[slot] {
		var is C.XWindowAttributes
		C.XGetWindowAttributes(x.d, w, &is)
		if is.all_event_masks&C.KeyPressMask != 0 || x.embeds(w) {
			takes = w
		}
	}
	x.gives(slot, takes)
}
