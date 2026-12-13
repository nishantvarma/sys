// raw is rs as a file holds it: runes undone.
func raw(rs []rune) string {
	var sb strings.Builder
	for _, r := range rs {
		if r&^0xFF == 0xDC00 {
			sb.WriteByte(byte(r))
		} else {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}
