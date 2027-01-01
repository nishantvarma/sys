// arc draws a round corner, by its arms a: a quarter circle, its edge
// smoothed, between straight ends that meet ─ and │ as box draws them.
func (b *bitmap) arc(a string) {
	left, right := centred(b.wide, b.thin())
	top, foot := centred(b.high, b.thin())
	mx, my := float64(left+right)/2, float64(top+foot)/2
	round := min(mx, my)
	for py := range b.high {
		for px := range b.wide {
			// from the middle, toward the arms
			x, y := float64(px)+0.5-mx, float64(py)+0.5-my
			if a[1] == '0' {
				x = -x
			}
			if a[2] == '0' {
				y = -y
			}
			off := min(math.Abs(x), math.Abs(y)) // from the line
			if x < round && y < round {
				from := math.Hypot(round-x, round-y)
				off = math.Abs(from - round)
			}
			in := max(0, min(1, float64(b.thin()+1)/2-off))
			b.set(image.Rect(px, py, px+1, py+1), uint8(255*in))
		}
	}
}
