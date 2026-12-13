// phrase is a cell's words as pieces a space apart (words), and their width.
func phrase(c *outline.Node, bold bool) ([]piece, int) {
	var out []piece
	w := 0
	for i, word := range words(c, palette.Fore, bold) {
		if i > 0 {
			out, w = append(out, piece{text: " "}), w+1
		}
		for _, p := range word {
			out, w = append(out, p), w+tty.Width(p.text)
		}
	}
	return out, w
}
