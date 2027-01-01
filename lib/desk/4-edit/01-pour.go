// Pour gives the desk a shape, and takes the places off that the hand gave.
func (d *Desk) Pour(shape string) {
	for _, l := range d.List() {
		l.At = nil
	}
	d.reshape(&d.Line, shape)
}
