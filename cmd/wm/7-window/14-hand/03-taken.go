// taken is what a button takes as it goes down, or nil where that is a
// program's, as all is in a window, and while a tab has the whole screen:
//
//	an edge     the left button sizes what it parts
//	the ground  a new group, and so it is anywhere after ` n
//	a tag       the left button carries what the name there says, a tab
//	            that has a line or the group; by a blank it moves the
//	            group, where that is on the desk. A click is on the name,
//	            and two on the own name of a loose one, or on none, fit it
//	            to what it shows; a right one has a group on the desk
//	            loose, or back
//	the desk's  a click goes to that group, or is on a name of its kind
//
// What a click is on is said by its path, for a tab may be called as a group
// is; and where that is none the word finds nothing, and does nothing.
func (v *window) taken(down int) *hand {
	if !v.sweeps && (v.s.whole || v.seen(v.at) != nil) {
		return nil
	}
	on, p := v.under(v.s.screen, v.at)
	h, name := &hand{from: v.at, run: on.Run}, v.name(v.at)
	in, edges := v.edges(v.at)
	switch {
	case down == 1 && len(edges) > 0 && !v.sweeps && p == nil &&
		!v.at.In(v.band(on).Inset(2)):
		h.shape = sizing(edges)
		h.does, h.was = v.size(h, in, edges), v.s.screen
	case v.sweeps || on.In == nil && name == "":
		h.run, h.shape = desk.Run{}, win.Sweep
		h.does = v.sweep(h, down)
	case on.In == nil && down == 1:
		word := "go"
		if v.s.screen.For(desk.Run{Group: name}).Kids == nil {
			word = "press"
		}
		h.shape, h.click = win.Hand, say(word, "%"+name)
	case !v.at.In(v.band(on)):
		return nil
	case down == 1:
		n := v.s.screen.For(desk.Run{Name: name})
		named := n == on || slices.Contains(on.Line.Kids, n.Line)
		if !named {
			n = on // by a blank, or a sign
		}
		tab := n.In.In != nil
		if tab && named || !tab && n.Line.Mark != "+" {
			h.shape, h.does = win.Move, v.carry(h, n, named)
		}
		if on.Hand && (name == "" || name == on.Run.Path()) {
			h.twice = fits(on.Run)
		}
		if name != "" {
			h.shape = win.Hand
		}
		h.click = say("press", "%"+name)
	case on.In != nil && on.In.In == nil:
		h.click = say("loose", "%"+on.Run.Path())
	}
	if h.click != nil && (name != "" || !on.Hand) {
		// a hand that clicks is not still: two letters, or a row
		h.slip = image.Rect(1-2*v.text.cell, 1-cellH, 2*v.text.cell,
			cellH).Add(v.at)
	}
	return h
}
