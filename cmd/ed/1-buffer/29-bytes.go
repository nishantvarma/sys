// bytes is the file as save writes it, a line break after each line.
func (b *buffer) bytes() []byte {
	var sb strings.Builder
	for i, ln := range b.lines {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(string(ln))
	}
	sb.WriteByte('\n')
	return []byte(sb.String())
}
