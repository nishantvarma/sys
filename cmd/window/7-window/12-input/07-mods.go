func mods(h win.Held) vt.Mod {
	var out vt.Mod
	if h.Shift {
		out |= vt.Shift
	}
	if h.Ctrl {
		out |= vt.Ctrl
	}
	if h.Alt {
		out |= vt.Alt
	}
	return out
}
