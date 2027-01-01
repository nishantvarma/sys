// Read reads a desk's text, and that of the names all desks share.
func Read(text, shared string) (*Desk, error) {
	d := &Desk{runs: map[string]bool{},
		Known: Known{Room: anywhere, By: map[string]string{}}}
	var err error
	if d.Names, err = readNames(text, ""); err == nil {
		d.shared, err = readNames(shared, "names: ")
	}
	return d, err
}
