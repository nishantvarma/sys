// viewed is the window given its view: kept, for its id, and its icon
// put on it (seticon)
func (v *window) viewed(e gioapp.ViewEvent) {
	v.view = e
	x, ok := e.(gioapp.X11ViewEvent)
	if !ok || !x.Valid() {
		return
	}
	icon := netwmicon()
	cards := make([]C.long, len(icon)) // a format of 32 is C's long
	for i, c := range icon {
		cards[i] = C.long(c)
	}
	C.seticon((*C.Display)(x.Display), C.Window(x.Window), &cards[0],
		C.int(len(cards)))
}
