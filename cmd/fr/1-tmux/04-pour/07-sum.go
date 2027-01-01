// sum puts the checksum that tmux asks for before a layout.
func sum(layout string) string {
	n := uint16(0)
	for _, c := range []byte(layout) {
		n = n>>1 + n<<15 + uint16(c)
	}
	return fmt.Sprintf("%04x,%s", n, layout)
}
