// group draws a group: its tag, the tabs under that, and the line around it
// all, two pixels wide. The line is blue where the group has the eye. Else it
// is in what its tabs say (says); where they say nothing, it is grey around
// the group before (groupBefore), and next to none around any other. One in
// the hand is drawn off its place, which is lit under it.
func (v *window) group(on *image.RGBA, g *desk.Spot) {
	out, line := v.frame(g), look.Bar
	if h := v.hand; h != nil && h.lifts.Is(g.Run) {
		v.cover(on, out, look.Selection)
		by := *on
		by.Rect = by.Rect.Sub(h.off)
		on, v.off = &by, h.off
	}
	if p := v.s.groupBefore(); p != nil && g.Holds(p.run) {
		line = look.Faint
	}
	line = cmp.Or(v.s.says(g, false), line)
	if g.Holds(v.s.eye.run) {
		line = look.Focus
	}
	v.cover(on, out, look.Back)
	v.names(on, g)
	in := out
	in.Min.Y = v.band(g).Max.Y
	v.tabs(on.SubImage(in).(*image.RGBA), g)
	box(on, out, hex(line))
	box(on, out.Inset(1), hex(line))
}
