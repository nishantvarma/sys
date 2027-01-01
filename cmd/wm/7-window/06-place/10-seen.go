// seen is the window of another program that is seen at a point, or nil.
func (v *window) seen(at image.Point) *other {
	for _, o := range v.s.others {
		s := v.slots[o.Slot]
		if at.In(s.At) && !slices.ContainsFunc(s.Over,
			func(r image.Rectangle) bool { return at.In(r) }) {
			return o
		}
	}
	return nil
}
