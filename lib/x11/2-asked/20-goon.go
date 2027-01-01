// goOn has X go on after what came at time t, and where pass is set it does
// that over again, as if we had not asked for it. Only what waits is answered,
// and what came before it, and once: where a window manager has each press
// first and passes it on, as bspwm does, X takes an answer to an older one for
// one to this, and the press is lost.
func (x *window) goOn(t C.Time, pass bool) {
	i := len(x.waits) - 1
	for i >= 0 && x.waits[i] != t {
		i--
	}
	if i < 0 {
		return
	}
	x.waits = x.waits[i+1:]
	if pass {
		x.down = 0
		C.XAllowEvents(x.d, C.ReplayKeyboard, t)
		C.XAllowEvents(x.d, C.ReplayPointer, t)
	} else {
		C.XUngrabKeyboard(x.d, t)
		C.XAllowEvents(x.d, C.AsyncPointer, t)
	}
	C.XFlush(x.d)
}
