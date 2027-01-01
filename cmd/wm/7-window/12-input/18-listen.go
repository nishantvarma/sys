// listen has the keys go to the window that has them in the tab with the eye,
// or here (win.Keys): all of them while the next one is the window's.
func (v *window) listen() {
	v.w.Keys(v.s.keyed(v.s.eye), v.chord || v.sweeps || v.bottom != nil)
}
