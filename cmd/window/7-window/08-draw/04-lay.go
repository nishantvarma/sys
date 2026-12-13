// lay draws rooms in r, stacked down or side by side, each taking its weight's
// share (share), and one that is split lays its own out the other way.
func (v *window) lay(on *image.RGBA, rooms []tabs.Room, r image.Rectangle,
	down bool) {
	var weights []int
	for _, s := range rooms {
		weights = append(weights, s.Weight)
	}
	share(on, r, down, weights, func(i int, part image.Rectangle) {
		if i == 0 && !down {
			part.Min.X++ // as after a rule, though none is there
		}
		if s := rooms[i]; len(s.Kids) > 0 {
			v.lay(on, s.Kids, part, !down)
		} else {
			v.slot(on, s.Name, part)
		}
	})
}
