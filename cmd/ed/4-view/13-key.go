// Key reads the next key. A mouse report becomes the key it means to ed
// (mouse), or a resize when it means none, so the loop draws again. ctrl-v
// pastes X's clipboard.
func (v *term) Key() (outline.Key, bool) {
	k, ok := v.t.ReadKey()
	if !ok {
		return outline.Key{}, false
	}
	switch k.Name {
	case tty.KMouse, tty.KMouseUp:
		if ev, said := v.mouse(k); said {
			return ev, true
		}
		return outline.Key{Name: tty.KResize}, true
	case "C-v":
		return outline.Key{Name: tty.KPaste,
			Text: tty.Get(tty.Clipboard)}, true
	}
	return outline.Key{Name: k.Token(), Text: k.Text}, true
}
