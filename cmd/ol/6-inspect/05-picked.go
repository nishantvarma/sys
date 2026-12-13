// picked is enter on a verb's row: a look, a lens of ol's own, turns to it
// where no frame holds the tabs, in place, as Tab does; else c runs the verb
// by its key on the object (`sh/c:/run the verb with that key/`). One that
// asks first is run on y, as the diff's X is (outline.Sure); the row to type a
// verb asks for one in the panel (typing). It is false on a row that is no
// verb.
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
	if i := lensNamed(lookOf(t.ID, key)); i >= 0 && !l.framed {
		l.turnTo(i)
		return "", true
	}
	if key == "verb" {
		name, _ := outline.Address(t.ID)
		top := folder(name)
		if repo, hash := commitOf(t.ID); hash != "" {
			top, name = repo, hash
		}
		return why(panel(top, typing, name)), true
	}
	if slices.Contains(n.Tags, "*") &&
		!outline.Sure(l.ui, n.Text+" "+nameOf(t.ID)) {
		return "", true
	}
	return why(outline.Start(exec.Command("c", "-x", t.ID, key))), true
}
