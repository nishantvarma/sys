// again is whether a left press on cell at, at time now, is the second of a
// double click, which is a right press, as on the terminal: the touchpad's
// (`cmd/ed/4-view/21-mouse.go:/tap/`). A third is a first.
func (v *window) again(at image.Point, now time.Duration) bool {
	soon := at == v.from && now-v.pressed < 400*time.Millisecond
	v.from, v.pressed = at, now
	if soon {
		v.pressed -= time.Second
	}
	return soon
}
