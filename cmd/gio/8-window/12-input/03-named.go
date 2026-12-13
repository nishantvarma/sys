// named is gio's keys as tty names them.
var named = map[key.Name]string{
	key.NameReturn: tty.KEnter, key.NameEnter: tty.KEnter,
	key.NameEscape: tty.KEsc, key.NameTab: tty.KTab,
	key.NameDeleteBackward: tty.KBack, key.NameDeleteForward: tty.KDel,
	key.NameUpArrow: tty.KUp, key.NameDownArrow: tty.KDown,
	key.NameLeftArrow: tty.KLeft, key.NameRightArrow: tty.KRight,
	key.NameHome: tty.KHome, key.NameEnd: tty.KEnd,
	key.NamePageUp: tty.KPgUp, key.NamePageDown: tty.KPgDn,
}
