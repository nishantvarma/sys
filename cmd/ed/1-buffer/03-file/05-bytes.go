// bytes is the file as save writes it, a line break after each line.
func (b *buffer) bytes() []byte {
	return []byte(strings.Join(b.strings(), NL) + NL)
}
