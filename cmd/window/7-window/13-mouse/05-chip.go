// chip is the button at a point on a slot's bar, by name, and the slot, or
// none.
func (v *window) chip(at image.Point) (slot, name string) {
	for _, b := range v.bars {
		for _, c := range b.chips {
			if at.In(v.across(b.area, c)) {
				return b.slot, c.Name
			}
		}
	}
	return "", ""
}
