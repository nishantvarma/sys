// Top is the group on the desk that a run is in, or else the desk.
func (d *Desk) Top(r Run) *Spot {
	in := d.tree().For(r).around()
	return in[max(0, len(in)-2)]
}
