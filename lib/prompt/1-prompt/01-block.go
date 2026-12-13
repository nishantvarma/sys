// Block is the last line of the block that starts at line i: the lines
// indented under it, and those that carry it on (carries). A blank line at
// the end is no part of it.
func Block(lines []string, i int) int {
	end := i
	for j := i + 1; j < len(lines); j++ {
		l := lines[j]
		switch {
		case blank(l):
		case indent(l) > indent(lines[i]),
			indent(l) == indent(lines[i]) && carries(l):
			end = j
		default:
			return end
		}
	}
	return end
}
