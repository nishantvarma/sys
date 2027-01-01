// place puts each slot where the picture has it, once that changes (show), and
// ends one that Slot made and that is not in it, with the windows there. One
// around a window that came by itself is only out of sight then, and ends with
// that (goes): it may have hid and shown again since the picture was made, and
// is in another by now. It hears no crossing meanwhile: a slot that comes
// under the pointer is none (crossed).
func (x *window) place(slots map[int]win.Slot) {
	now, moved := map[C.Window]win.Slot{}, map[C.Window]int{}
	for n, s := range slots {
		w := cmp.Or(x.frame(n).w, C.Window(n))
		if w == C.Window(n) && !x.made[w] {
			continue // what came there has gone
		}
		was := x.slots[w]
		if now[w] = s; s.At != was.At ||
			!slices.Equal(s.Over, was.Over) {
			moved[w] = n
		}
	}
	for w := range x.slots {
		switch _, stays := now[w]; {
		case stays:
		case x.made[w]:
			C.XDestroyWindow(x.d, w)
			delete(x.made, w)
		default:
			x.show(w, win.Slot{})
		}
	}
	x.slots = now
	hear := func(mask C.long) {
		for w := range now {
			if !x.made[w] {
				C.XSelectInput(x.d, w, mask|asked)
			} else {
				C.XSelectInput(x.d, w, mask)
			}
		}
	}
	if len(moved) > 0 {
		hear(slotted)
		defer hear(slotted | crossing)
	}
	for w, n := range moved {
		x.show(w, now[w])
		if w == C.Window(n) {
			continue
		}
		// in sight, or not (ICCCM), and all over the screen (EWMH)
		is, full := C.long(C.NormalState), []C.long(nil)
		switch now[w].At {
		case image.Rectangle{}:
			is = C.IconicState
		case x.pic.Rect:
			full = []C.long{C.long(
				x.atom("_NET_WM_STATE_FULLSCREEN"))}
		}
		x.state(C.Window(n), is)
		x.set(C.Window(n), "_NET_WM_STATE", C.XA_ATOM, full...)
	}
}
