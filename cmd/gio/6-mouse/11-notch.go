// notch is whether a turn of the wheel at time at is a notch not yet taken. X
// reports a notch twice, as its button pressed and let go at one time, so a
// turn the same way at the time of the last is that notch again.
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
