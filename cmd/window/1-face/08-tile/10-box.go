// box draws straight lines, by their arms a (arms). An arm runs from the
// cell's edge to the far side of the lines it meets, so a corner is whole. A
// double one is then opened down its middle, but for where a light line caps
// it or crosses it, ╓ or ╫, and not where one only ends on it, ╟.
func (b *bitmap) box(a string) {
	thin := b.thin()
	wide := func(i int) int { return int(a[i%4]-'0') * thin }
	side := func(i int) int { return max(wide(i+1), wide(i+3)) }
	for i := range 4 {
		b.set(b.arm(i, wide(i), side(i)), 255)
	}
	for i := range 4 {
		if a[i] == '3' {
			b.set(b.arm(i, thin, min(thin, side(i))), 0)
		}
	}
	double := strings.Count(a, "3")
	if double > 0 && strings.Count(a, "1") >= double {
		up, right := b.arm(0, thin, thin), b.arm(1, thin, thin)
		b.set(up.Intersect(right), 255)
	}
}
