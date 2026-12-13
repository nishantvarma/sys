// picked is enter on a verb's row: a look, a lens of ol's own, turns to it
// where no frame holds the tabs, in place, as Tab does; else c runs the verb
// by its key on the object (`sh/c:/-x runs the one/`). One that asks first is
// run on y, as the diff's X is (outline.Sure); the row to type a verb asks for
// one in the panel (typing). It is false on a row that is no verb.
func picked(l *lensing) (string, bool) {
	t := l.made.tree
	way := trail(t.Kids, l.cursor())
	if len(way) == 0 {
		return "", false
	}
	n := way[len(way)-1]
	key, ok := strings.CutPrefix(n.ID, "inspect#")
	if !ok || n.Kind != "item" {
		return "", false
	}
	if _, i, ok := lensNamed(lookOf(t.ID, key)); ok && !l.framed {
		l.last, l.lens, l.fixed = l.lens, i, false
		return "", true
	}
	path, _ := outline.Address(t.ID)
	if key == "verb" {
		return why(panel(folder(path), typing, path)), true
	}
	if slices.Contains(n.Tags, "*") &&
		!outline.Sure(l.ui, n.Text+" "+nameOf(t.ID)) {
		return "", true
	}
	return why(start(exec.Command("c", "-x", t.ID, key))), true
}
