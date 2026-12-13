// wake has the next frame drawn at time at, unless one comes before.
func (v *window) wake(at time.Time) {
	if at.Before(v.next) {
		v.next = at
	}
}
