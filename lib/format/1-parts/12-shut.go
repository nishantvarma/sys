// shut is the line that shuts the fence on line i, or len(ls) for none.
func shut(ls []line, i int) int {
	f, j := fence(ls[i].text), i+1
	for j < len(ls) && !strings.HasPrefix(ls[j].text, f) {
		j++
	}
	return j
}
