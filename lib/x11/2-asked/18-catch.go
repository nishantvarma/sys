// catch has X give us the key ` before any window in us, whatever lock is on,
// or each key where the host wants all, and hold the next ones till it says
// (Heard). Where ` is typed with a key held, as on some layouts, that key
// alone is another letter, and is not taken. None is while a menu or a lock
// has them all, and one that another program asked X for, as sxhkd does, is
// that one's.
func (x *window) catch() {
	C.XUngrabKey(x.d, C.AnyKey, C.AnyModifier, x.w)
	grab := func(key C.int, held C.uint) {
		C.XGrabKey(x.d, key, held, x.w, C.False, C.GrabModeAsync,
			C.GrabModeSync)
	}
	num := C.XkbKeysymToModifiers(x.d, C.XK_Num_Lock)
	key := C.XKeysymToKeycode(x.d, C.XK_grave)
	switch alone := C.XkbKeycodeToKeysym(x.d, key, 0, 0); {
	case x.all:
		grab(C.AnyKey, C.AnyModifier)
	case alone == C.XK_grave:
		for _, lock := range []C.uint{0, C.LockMask, num,
			C.LockMask | num} {
			grab(C.int(key), lock)
		}
	}
}
