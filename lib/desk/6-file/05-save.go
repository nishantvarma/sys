// Save puts a desk's text as that of a window, where it is another than the
// one that was read. None is put that reads back otherwise or cannot be laid.
func (d *Desk) Save(window string) error {
	if d.String() == d.raw {
		return nil
	}
	if err := d.reads(); err != nil {
		return err
	}
	return state.Put(state.Path("desk", window), []byte(d.String()))
}
