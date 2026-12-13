// times does act, key k's, n times, for a count replays the key: 3w is w w w.
// It ends where an insert begins, for that would type the rest. What the first
// asked for, f's letter, is given to the rest (ask), and typed once. A second
// . waits till the keys the first put back are said, and goes on from there.
func (e *editor) times(n int, k tty.Key, act func(*editor)) {
	typed, fed, edits := len(e.typed), len(e.fed), e.b.edits
	act(e)
	if len(e.fed) > fed {
		for range n - 1 {
			e.fed = append(e.fed, k)
		}
		return
	}
	asked := slices.Clone(e.typed[typed:])
	for i := 1; i < n && e.mode == normal; i++ {
		e.fed = slices.Concat(asked, e.fed)
		act(e)
		e.typed = e.typed[:typed+len(asked)]
	}
	if e.b.edits != edits {
		e.ext = false // an edit ends v
	}
}
