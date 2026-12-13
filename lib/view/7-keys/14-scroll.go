// scroll is the act of a key that scrolls a picture, lines on and pages on,
// back where negative. Its top goes no higher than the first line, and drawing
// stops it at the last page. The cursor stays.
func scroll(lines, pages int) func(v *Term, _ string) (string, bool) {
	return func(v *Term, _ string) (string, bool) {
		_, h := v.Size()
		top, foot := v.chrome(h)
		v.top = max(0, v.top+lines+pages*max(1, h-top-foot-1))
		return "", false
	}
}
