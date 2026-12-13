func (normalMode) key(e *editor, k tty.Key) {
	tok := k.Token()
	// a bare 0 is the line-start motion; it joins only a count under way
	if len(tok) == 1 && '0' <= tok[0] && tok[0] <= '9' &&
		(tok != "0" || e.count > 0) {
		e.count = min(e.count*10+int(tok[0]-'0'), countMax)
		return
	}
	// a shifted key with no row of its own runs its motion, growing
	act := normalMap[tok]
	if act == nil && e.grow(k) {
		return
	}
	if act == nil {
		e.count = 0
		return
	}
	// a count replays the key: 3w is w w w. It ends where an insert
	// begins, for that would type the rest. What the first asked for, f's
	// letter, is given to the rest (ask), and typed once. A second . waits
	// till the keys the first put back are said, and goes on from there.
	n := max(1, e.count)
	e.count = 0
	typed, fed, edits := len(e.typed), len(e.fed), e.b.edits
	act(e)
	if len(e.fed) > fed {
		for range n - 1 {
			e.fed = append(e.fed, k)
		}
		return
	}
	asked := slices.Clone(e.typed[typed:])
	for i := 1; i < n && e.mode == e.nor; i++ {
		e.fed = slices.Concat(asked, e.fed)
		act(e)
		e.typed = e.typed[:typed+len(asked)]
	}
	if e.b.edits != edits {
		e.ext = false // an edit ends v
	}
}
