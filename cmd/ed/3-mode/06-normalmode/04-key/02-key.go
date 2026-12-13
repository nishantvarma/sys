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
	n := max(1, e.count)
	e.count = 0
	if act != nil {
		e.times(n, k, act)
	}
}
