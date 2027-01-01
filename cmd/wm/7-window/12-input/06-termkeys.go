// termKeys is the keys as vt names them; f1, f11 and f12 are left out, for
// they are the window's own (windowKeys).
var termKeys = map[string]vt.Key{
	tty.KUp: vt.Up, tty.KDown: vt.Down,
	tty.KLeft: vt.Left, tty.KRight: vt.Right,
	tty.KHome: vt.Home, tty.KEnd: vt.End,
	tty.KPgUp: vt.PageUp, tty.KPgDn: vt.PageDown,
	tty.KDel: vt.Delete, tty.KBack: vt.Backspace,
	tty.KEnter: vt.Enter, tty.KTab: vt.Tab, tty.KEsc: vt.Esc,
	"F2": vt.F2, "F3": vt.F3, "F4": vt.F4, "F5": vt.F5, "F6": vt.F6,
	"F7": vt.F7, "F8": vt.F8, "F9": vt.F9, "F10": vt.F10,
}
