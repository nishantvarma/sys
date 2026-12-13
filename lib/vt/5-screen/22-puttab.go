// puttab moves the cursor n tab stops right, or left for n less than 0,
// st's tputtab: to the line's end or its start where none is left.
func (t *Term) puttab(n int) {
	x := t.c.x
	if n > 0 {
		for x < t.cols && n > 0 {
			n--
			for x++; x < t.cols && !t.tabs[x]; x++ {
			}
		}
	} else if n < 0 {
		for x > 0 && n < 0 {
			n++
			for x--; x > 0 && !t.tabs[x]; x-- {
			}
		}
	}
	t.c.x = limit(x, 0, t.cols-1)
}
