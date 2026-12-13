func (normalMode) key(e *editor, k tty.Key) {
	tok := k.Token()
	if tok != "q" { // any other key disarms a pending dirty-quit
		e.armed = false
	}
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
	// a count replays the key: 3w is w w w. The rest go through the
	// current mode, so after i, c or o insert takes them.
	n := max(1, e.count)
	e.count = 0
	act(e)
	for i := 1; i < n; i++ {
		e.armed = false
		e.mode.key(e, k)
	}
}
