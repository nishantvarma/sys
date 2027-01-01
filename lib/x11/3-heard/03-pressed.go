// pressed is a key by its name (names), or by its text. One with ctrl held is
// read as if it were not, for its text is the letter and not a control rune. A
// key with neither name nor text, as shift alone, or with more than fits, is
// none, and so is one with super held, the desktop's: then the next go on at
// once (catch).
func (x *window) pressed(e *C.XKeyEvent) {
	k := win.Key{Held: held(e.state),
		Time: time.Duration(e.time) * time.Millisecond}
	e.state &^= C.ControlMask
	var sym C.KeySym
	var text [64]C.char
	n := C.Xutf8LookupString(x.letters, e, &text[0], C.int(len(text)),
		&sym, nil)
	if k.Name = names[sym]; k.Name == "" && int(n) <= len(text) {
		k.Text = C.GoStringN(&text[0], n)
	}
	if k.Name+k.Text == "" || e.state&C.Mod4Mask != 0 {
		C.XUngrabKeyboard(x.d, e.time)
		return
	}
	x.holds(e.time, false)
	x.events <- win.Event{Key: &k}
}
