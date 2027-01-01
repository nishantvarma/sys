// paint is row n as its lines, w wide: the cursor's edge, then an outline's
// part (branch) or a row's name in its kind's look, then its facts from column
// at, none when at is 0. A name too long is cut short before them, as are a
// code and a commit; any other outline part wraps, its later lines hung where
// its text starts (hang). Marks are faint, so that names are the loudest
// thing.
func (v *Term) paint(n *tree.Node, w, at int,
	here *tree.Node) []*ink {
	on := n == here
	bg, edge := "", " "
	switch {
	case on:
		bg, edge = look.Bar, v.edge()
	case n.Sel:
		bg = look.Rule
	}
	l, f, end := look.Of(n.Kind), v.facts(n), w-1
	if f != "" && at > 0 {
		end = at - 2
	}
	k := (&ink{}).add(edge, look.Accent, bg, false).pad(margin, bg)
	lines := []*ink{k}
	if v.isOutline() {
		v.branch(k, n, bg, on, end)
		// code, a diff's line and a commit are cut, as set code is
		if n.Kind != "code" && n.Kind != "commit" &&
			!written(n.Kind) {
			lines = k.wrap(end, v.hang(n), bg)
		}
	} else {
		k.add(printable(n.Text), l.Color, bg, on)
		k.add(l.Mark, look.Faint, bg, false)
	}
	if f != "" && at > 0 {
		lines[0].clip(end).pad(at, bg).add(f, l.Said, bg, false)
	}
	for _, k := range lines {
		k.clip(w-1).pad(w, bg)
	}
	return lines
}
