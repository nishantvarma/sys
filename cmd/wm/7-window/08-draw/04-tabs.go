// tabs draws what shows in a group, or on the desk: a group that is one
// (group); and what runs for a tab, with a line around it in the middle of
// what parts it from the next. What the hand lifts lies on top.
func (v *window) tabs(on *image.RGBA, in *desk.Spot) {
	x, y := v.text.cell, cellH
	lifted := func(k *desk.Spot) int {
		if h := v.hand; h != nil && h.lifts.Is(k.Run) {
			return 1
		}
		return 0
	}
	ks := v.s.order(in)
	slices.SortStableFunc(ks, func(a, b *desk.Spot) int {
		return lifted(a) - lifted(b)
	})
	for _, k := range ks {
		if k.Kids != nil {
			v.group(on, k)
			continue
		}
		at := v.body(k.At)
		box(on, image.Rect(at.Min.X-2*x+x/2, at.Min.Y-y/2,
			at.Max.X+x+x/2+1, at.Max.Y+y/2+1), hex(look.Quiet))
		if p := v.s.program(k.Run); p != nil &&
			!(v.s.whole && p == v.s.eye) { // that is drawn later
			v.program(on.SubImage(at).(*image.RGBA), p)
		}
	}
}
