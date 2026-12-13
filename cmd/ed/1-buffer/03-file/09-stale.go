// stale is whether the file on disk is no longer the one ed last read or
// wrote. One that is gone, or cannot be read, is not: ed's text is then all
// there is of it.
func (b *buffer) stale() bool {
	on, err := os.ReadFile(b.path)
	return err == nil && sha256.Sum256(on) != b.disk
}
