// mods is gio's modifiers as vt names them
func mods(m key.Modifiers) vt.Mod {
	var out vt.Mod
	if m.Contain(key.ModShift) {
		out |= vt.Shift
	}
	if m.Contain(key.ModCtrl) {
		out |= vt.Ctrl
	}
	if m.Contain(key.ModAlt) {
		out |= vt.Alt
	}
	if m.Contain(key.ModSuper) {
		out |= vt.Super
	}
	return out
}
