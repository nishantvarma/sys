// Copy is the desk as it reads, which is no other's to change, or what is
// wrong with it (reads).
func (d *Desk) Copy() (*Desk, error) {
	if err := d.reads(); err != nil {
		return nil, err
	}
	return Read(d.String(), d.shared.String())
}
