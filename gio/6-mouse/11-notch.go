// notch is whether a turn of the wheel, dy past 0 down, at time at, is a
// notch not yet taken: X says a notch twice, its button pressed and let
// go at one time, and a turn the same way at the time of the last is
// that notch again
func (p *pane) notch(dy float32, at time.Duration) bool {
	way := 1
	if dy < 0 {
		way = -1
	}
	if way == p.way && at == p.turned {
		return false
	}
	p.way, p.turned = way, at
	return true
}
