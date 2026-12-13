// parsed is the lines a file's bytes hold, one at least. The break that ends
// the last starts no line.
func parsed(data []byte) [][]rune {
	var lines [][]rune
	for _, ln := range strings.Split(string(data), "\n") {
		lines = append(lines, runes(ln))
	}
	if n := len(lines); n > 1 && len(lines[n-1]) == 0 {
		lines = lines[:n-1]
	}
	return lines
}
