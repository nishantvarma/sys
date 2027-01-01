// dark is whether a cursor that blinks is in its dark half, half a second in
// each, and asks for the picture that turns it. It starts lit at each key, and
// after five blinks without one it stays lit, so that a window at rest draws
// nothing.
func (v *window) dark() bool {
	const half = 500 * time.Millisecond
	still := time.Since(v.struck)
	if still >= 10*half {
		return false
	}
	n := still / half
	v.wake(v.struck.Add((n + 1) * half))
	return n%2 == 1
}
