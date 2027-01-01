// Means is what runs for a name to who reads it, or types to it (Find): where
// a group runs nothing itself, the first tab that it shows, or would.
func (d *Desk) Means(name string, from Run) (Run, error) {
	n, err := d.Find(name, from)
	if err != nil {
		return Run{}, err
	}
	d.inside(n.group(), anywhere) // it shows none, where that is wrong
	if on := n.Shown(); n.Run.Text == "" && len(on) > 0 {
		n = on[0]
	}
	return n.Run, nil
}
