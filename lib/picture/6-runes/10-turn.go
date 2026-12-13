// turn is the corner where a line moving down (d 1) or up (d -1) goes on
// right (h 1) or left (h -1): it joins the side the line came from to the
// side it leaves by. Where a line moving across goes on down or up, the
// corner joins the other two sides, turn(-d, -h).
func turn(d, h int) rune {
	switch {
	case d > 0 && h > 0:
		return '└'
	case d > 0 && h < 0:
		return '┘'
	case d < 0 && h > 0:
		return '┌'
	default:
		return '┐'
	}
}
