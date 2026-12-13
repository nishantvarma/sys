// csiKey maps a CSI sequence's parameters and final byte to a named key:
// one lettered or numbered (Held), its modifiers after a ;, one more than
// the sum of those held, as xterm says them, shift 1, alt 2, ctrl 4;
// focus in and out, the bare I and O; and an SGR mouse report,
// <button;x;y, M for a press or a move and m for a release.
func csiKey(params string, final byte) (Key, bool) {
	if p, ok := strings.CutPrefix(params, "<"); ok {
		f := strings.Split(p, ";")
		if len(f) != 3 || final != 'M' && final != 'm' {
			return Key{}, false
		}
		var n [3]int
		for i, s := range f {
			v, err := strconv.Atoi(s)
			if err != nil {
				return Key{}, false
			}
			n[i] = v
		}
		return mouseKey(n[0], n[1], n[2], final == 'm'), true
	}
	num, mod, _ := strings.Cut(params, ";")
	name, ok := lettered[final]
	if final == '~' {
		name, ok = numbered[num]
	}
	if ok {
		m, _ := strconv.Atoi(mod)
		m = max(0, m-1)
		return Key{Name: Held(name, m&4 != 0, m&1 != 0)}, true
	}
	switch final {
	case 'I':
		return Key{Name: KFocus}, true
	case 'O':
		return Key{Name: KBlur}, true
	}
	return Key{}, false
}
