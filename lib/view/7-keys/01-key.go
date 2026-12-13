// Key reads the next key, does what is the view's own (Handle), and hands back
// the first that is the program's. The mouse is read as a click (mouse).
func (v *Term) Key() (outline.Key, bool) {
	for {
		k, ok := v.t.ReadKey()
		if !ok {
			return outline.Key{}, false
		}
		if k.Name == tty.KMouse || k.Name == tty.KMouseUp {
			if ev, theirs := v.mouse(k); theirs {
				return ev, true
			}
			continue
		}
		if ev, theirs := v.Handle(k); theirs {
			return ev, true
		}
	}
}
