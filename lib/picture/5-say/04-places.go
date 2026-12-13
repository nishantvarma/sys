// places are where m's word can stand, nearest its line's middle first:
// where route put it; then, beside a line going down, each row
// between its boxes, outward from the middle, at the side route gave and
// then the other, a cell from the line, past a bend at the head's side;
// or over and under a line going across, slid along it either way.
func (m *arrow) places() []place {
	out := []place{{m.said, m.anchor}}
	x0, y0, x1, y1 := m.tail[0], m.tail[1], m.head[0], m.head[1]
	if y0 == y1 {
		// the rows over and under the one the line is drawn on
		r := math.Floor(y0)
		lo, hi := min(x0, x1), max(x0, x1)
		half := float64(runes(m.label)) / 2
		for d := 0.0; d <= hi-lo; d++ {
			for _, x := range []float64{m.said[0] - d,
				m.said[0] + d} {
				if x-half < lo || x+half > hi {
					continue
				}
				for _, y := range []float64{r - 0.8, r + 1.2} {
					at := [2]float64{x, y}
					out = append(out, place{at, "middle"})
				}
			}
		}
		return out
	}
	// the rows the line goes down, as runes draws it, bent once
	iy0, iy1, d := int(y0), int(y1), sign(int(y1)-int(y0))
	bend := iy1
	if int(x0) != int(x1) {
		bend = iy0 + (iy1-iy0)/2
	}
	other := map[string]string{"start": "end", "end": "start"}
	mid := iy0 + (iy1-iy0)/2
	for k := 0; k <= abs(iy1-iy0); k++ {
		for _, y := range []int{mid - k, mid + k} {
			if (y-iy0)*d <= 0 || (iy1-y)*d <= 0 ||
				y == bend && bend != iy1 {
				continue
			}
			c := float64(int(x1))
			if (bend-y)*d > 0 {
				c = float64(int(x0))
			}
			for _, a := range []string{m.anchor, other[m.anchor]} {
				x := c - 0.5
				if a == "start" {
					x = c + 1.5
				}
				out = append(out, place{[2]float64{x,
					float64(y)}, a})
			}
		}
	}
	return out
}
