// Held is a key's name with ctrl or shift held, as every view names it:
// C- and S- before it, ctrl first, C-S-LEFT. tty reads the modifiers
// from what a terminal sends, gio from its window's events. Only the
// keys that move, and delete, take both, and backspace takes ctrl (see
// erases); any other modifier reads as none, as a terminal sends shift
// and return as return.
func Held(name string, ctrl, shift bool) string {
	if name == KBack && ctrl {
		return "C-" + KBack
	}
	if !moves[name] {
		return name
	}
	if shift {
		name = "S-" + name
	}
	if ctrl {
		name = "C-" + name
	}
	return name
}
