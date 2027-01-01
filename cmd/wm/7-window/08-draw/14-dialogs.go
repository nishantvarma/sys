// dialogs draws the line around each window that lies over a tab, and notes
// its slot: in the middle of that, or of the screen for one over none, at the
// size that it asks for, and whole above the bottom row. The one that was used
// last lies on top. Over what has the whole screen only its own lie.
func (v *window) dialogs() {
	room := v.pic.Rect.Max
	if !v.s.whole {
		room.Y = (v.s.h - 1) * cellH
	}
	for _, o := range v.s.others {
		in := v.pic.Rect
		if o.of != nil {
			in = v.bodyOf(o.of)
		}
		if !o.over || in.Empty() || v.s.whole && o.of != v.s.eye {
			continue
		}
		size := image.Pt(min(o.By.Size.X, room.X),
			min(o.By.Size.Y, room.Y))
		at := in.Min.Add(in.Max).Sub(size).Div(2)
		at.X = max(0, min(at.X, room.X-size.X))
		at.Y = max(0, min(at.Y, room.Y-size.Y))
		r := image.Rectangle{Min: at, Max: at.Add(size)}
		v.cover(v.pic, r.Inset(-1), look.Faint)
		v.slots[o.Slot] = win.Slot{At: r}
	}
}
