// dark is whether a cursor that blinks is in its dark half, half a second in
// each, and asks for the frame that turns it. It starts lit at each key, and
// after five blinks without one it stays lit, so that a window at rest draws
// nothing.
func (v *window) dark(gtx layout.Context) bool {
	const half = 500 * time.Millisecond
	still := gtx.Now.Sub(v.struck)
	if still < 0 || still >= 10*half {
		return false
	}
	n := still / half
	gtx.Execute(op.InvalidateCmd{At: v.struck.Add((n + 1) * half)})
	return n%2 == 1
}
