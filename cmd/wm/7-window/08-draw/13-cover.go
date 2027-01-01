// cover fills r with a colour, and has it lie over the slots that are in the
// picture already, as far off its place as the hand has it (group).
func (v *window) cover(on *image.RGBA, r image.Rectangle, c string) {
	fill(on, r, hex(c))
	r = r.Add(v.off)
	for n, s := range v.slots {
		if r.Overlaps(s.At) {
			s.Over = append(s.Over, r)
			v.slots[n] = s
		}
	}
}
