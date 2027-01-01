// Keys gives the keys away (focus), and has each heard here first, or only `
// (catch). While X's focus is another program's it is so once we have that.
func (x *window) Keys(slot int, all bool) {
	x.keys.Lock()
	defer x.keys.Unlock()
	if x.all != all {
		x.all = all
		x.catch()
	}
	if w := C.Window(slot); x.has != w {
		x.has = w
		x.focus()
	}
	C.XFlush(x.d)
}
