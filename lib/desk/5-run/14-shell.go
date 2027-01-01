// Shell is the first terminal of a desk, or why there is none.
func (d *Desk) Shell() (Run, error) {
	for _, r := range d.Runs() {
		if Terminal(r.Text) {
			return r, nil
		}
	}
	return Run{}, errors.New("no terminal")
}
