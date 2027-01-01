// Find is the spot that a word of fr is about: the one that it names, or with
// no name the one that it is said from.
func (d *Desk) Find(name string, from Run) (*Spot, error) {
	s := d.tree()
	n := s.For(from)
	if name != "" {
		if n = n.find(name); n == nil {
			return nil, fmt.Errorf("%s names nothing", name)
		}
	}
	if n == s {
		return nil, errors.New("which name?")
	}
	return n, nil
}
