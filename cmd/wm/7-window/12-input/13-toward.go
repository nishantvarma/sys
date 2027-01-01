// toward is a key that gives the eye to the tab next to the one that has it,
// the way x, y points, as tmux's select-pane -L, -R, -U and -D do. Of those
// past that edge and across from it, it is the one that had the eye last.
func toward(x, y int) func(*window) {
	return func(v *window) {
		from := v.bodyOf(v.s.eye)
		way := from.Union(from.Add(image.Pt(x, y).Mul(1 << 20)))
		for _, p := range v.s.sight() {
			if p != v.s.eye && v.bodyOf(p).Overlaps(way) {
				v.s.front(p)
				return
			}
		}
	}
}
