// carve makes a pane of each slot (part).
func (o *opening) carve() error {
	return o.part(o.slots, false)
}
