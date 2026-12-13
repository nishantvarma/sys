// typed hands a terminal a key, taking the view live first: a named one as vt
// names it, or the letter that ctrl or alt is held with. Plain text goes by
// letter.
func typed(t *vt.Term, k win.Key) {
	live(t)
	if named, ok := termKeys[k.Name]; ok {
		t.Key(named, mods(k.Held))
		return
	}
	for _, r := range k.Text {
		t.Type(r, mods(k.Held))
	}
}
