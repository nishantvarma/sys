// termkeys is gio's keys as vt names them; f1, f11 and f12 are left out, for
// they are the window's own (input).
var termkeys = map[key.Name]vt.Key{
	key.NameUpArrow: vt.Up, key.NameDownArrow: vt.Down,
	key.NameLeftArrow: vt.Left, key.NameRightArrow: vt.Right,
	key.NameHome: vt.Home, key.NameEnd: vt.End,
	key.NamePageUp: vt.PageUp, key.NamePageDown: vt.PageDown,
	key.NameDeleteForward: vt.Delete, key.NameDeleteBackward: vt.Backspace,
	key.NameReturn: vt.Enter, key.NameEnter: vt.Enter,
	key.NameTab: vt.Tab, key.NameEscape: vt.Esc,
	key.NameF2: vt.F2, key.NameF3: vt.F3, key.NameF4: vt.F4,
	key.NameF5: vt.F5, key.NameF6: vt.F6, key.NameF7: vt.F7,
	key.NameF8: vt.F8, key.NameF9: vt.F9, key.NameF10: vt.F10,
}
