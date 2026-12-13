// lay sizes every box and places it: the lanes one under another, as far
// apart as boxes stacked are, all as wide as the widest, right of the
// column their labels take.
func (f *Picture) lay() {
	w := 0
	for _, l := range f.lanes {
		l.size(0, f)
		w = max(w, l.w)
		left := []string{l.label}
		if len(l.kids) > 0 {
			left = append(left, l.lines...)
		}
		f.left = max(f.left, widest(left...)+2)
	}
	y := 0
	for i, l := range f.lanes {
		if i > 0 {
			y += f.apart(f.lanes, i, false)
		}
		l.place(f.left, y, w, l.h, 0, f)
		y += l.h
	}
	f.w, f.h = f.left+w, y
}
