// typed hands a terminal a key pressed, the view taken live first: a
// named one as vt names it, with the modifiers held, or, with ctrl or
// alt held, its rune, which gio then gives as a key and not as text;
// plain text comes as text (input).
func typed(t *vt.Term, e key.Event) {
	t.Scroll(-t.Back())
	m := mods(e.Modifiers)
	if k, ok := termkeys[e.Name]; ok {
		t.Key(k, m)
		return
	}
	r := []rune(string(e.Name))
	switch {
	case m&(vt.Ctrl|vt.Alt) == 0:
	case e.Name == key.NameSpace:
		t.Type(' ', m)
	case len(r) == 1 && m&vt.Shift == 0:
		t.Type(unicode.ToLower(r[0]), m)
	case len(r) == 1:
		t.Type(r[0], m)
	}
}
