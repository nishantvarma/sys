// Heard has X go on with what it holds since the key or the press of a time
// (goOn).
func (x *window) Heard(at time.Duration, pass bool) {
	x.keys.Lock()
	defer x.keys.Unlock()
	x.goOn(C.Time(at/time.Millisecond), pass)
}
