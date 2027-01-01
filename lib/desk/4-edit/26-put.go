// Put puts a group on the desk where the hand has it (aside).
func (d *Desk) Put(name string, at Place) error {
	l := named(d.List(), name)
	if l == nil {
		return fmt.Errorf("%s is no group", name)
	}
	l.At = d.aside(l, at)
	return nil
}
