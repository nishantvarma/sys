// called is the line that names a shape so, on the desk or as all desks share.
func (d *Desk) called(name string) *Line {
	for _, in := range []*Names{d.Names, d.shared} {
		if l := named(in.Kids, name); l != nil && l.isShape() {
			return l
		}
	}
	return nil
}
