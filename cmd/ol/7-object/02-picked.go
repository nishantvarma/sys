// pick is enter on the object lens (`objectKeys`): a verb's row is picked,
// the object's own is looked at, as a right click looks (open).
func pick(l *lensing, ev outline.Key) string {
	if said, ok := picked(l); ok {
		return said
	}
	return l.open(ev)
}

// picked is enter on a verb's row: a look, a lens of ol's own, turns to it
// where no frame holds the tabs, in place, as Tab does; else p runs the verb
// by its key on the object (`sh/p:/as a menu picks one/`).
// One that asks first says what it would do, and enter again does it, as the
// diff's d does; the row to type a verb asks for one in the panel (typing).
// It is false on a row that is no verb.
func picked(l *lensing) (string, bool) {
	t := l.made.tree
	way := trail(t.Kids, l.cursor())
	if len(way) == 0 {
		return "", false
	}
	n := way[len(way)-1]
	key, ok := strings.CutPrefix(n.ID, "object#")
	if !ok || n.Kind != "item" {
		return "", false
	}
	if _, i, ok := lensNamed(lookOf(t.ID, key)); ok && !l.framed {
		l.last, l.lens, l.fixed = l.lens, i, false
		return "", true
	}
	path, _ := outline.Address(t.ID)
	if key == "verb" {
		if err := panel(folder(path), typing, path); err != nil {
			return err.Error(), true
		}
		return "", true
	}
	if slices.Contains(n.Tags, "*") && (l.armed == nil ||
		l.armed.ID != n.ID) {
		l.armed = n
		return nameOf(path) + " — enter again to " + n.Text,
			true
	}
	c := exec.Command("p", "-v", key, t.ID)
	if err := c.Start(); err != nil {
		return err.Error(), true
	}
	go c.Wait() // reaped
	return "", true
}
