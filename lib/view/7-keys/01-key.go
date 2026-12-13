// Key reads the next key, and does what is the view's own (Handle). One that
// is not the program's comes as a resize, as in ed's view
// (`cmd/ed/4-view/15-key.go`), for a program that draws once for all the keys
// that wait has not drawn yet.
func (v *Term) Key() (outline.Key, bool) {
	k, ok := v.t.ReadKey()
	if !ok {
		return outline.Key{}, false
	}
	if ev, theirs := v.Handle(k); theirs {
		return ev, true
	}
	return outline.Key{Name: tty.KResize}, true
}
