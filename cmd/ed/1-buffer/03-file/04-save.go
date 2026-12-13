// save refuses when the file has changed since ed last read or wrote it:
// R reads it, and then u brings the buffer back over it. A file that is
// gone is written anew, and one that cannot be read may have changed.
func (b *buffer) save() error {
	on, err := os.ReadFile(b.path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		// gone: nothing to write over
	case err != nil:
		return err
	case sha256.Sum256(on) != b.disk:
		return errors.New("changed on disk — " +
			"R reads it, u brings yours back")
	}
	data := b.bytes()
	if err := put(b.path, data); err != nil {
		return err
	}
	b.disk = sha256.Sum256(data)
	b.dirty = false
	return nil
}
