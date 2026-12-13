// headed is the line that ends what the head on line i heads, the next head as
// high, past any code, or len(ls) for none.
func headed(ls []line, i int) int {
	for j := i + 1; j < len(ls); j++ {
		if fence(ls[j].text) != "" {
			j = shut(ls, j)
			continue
		}
		h := head(ls[j].text)
		if h > 0 && h <= head(ls[i].text) && ls[j].in <= ls[i].in {
			return j
		}
	}
	return len(ls)
}
