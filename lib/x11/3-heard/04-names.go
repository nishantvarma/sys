// names is the keys that have a name, the number pad's too.
var names = map[C.KeySym]string{
	C.XK_Escape: tty.KEsc, C.XK_BackSpace: tty.KBack,
	C.XK_Tab: tty.KTab, C.XK_ISO_Left_Tab: tty.KTab, // with shift
	C.XK_Return: tty.KEnter, C.XK_KP_Enter: tty.KEnter,
	C.XK_Up: tty.KUp, C.XK_KP_Up: tty.KUp,
	C.XK_Down: tty.KDown, C.XK_KP_Down: tty.KDown,
	C.XK_Left: tty.KLeft, C.XK_KP_Left: tty.KLeft,
	C.XK_Right: tty.KRight, C.XK_KP_Right: tty.KRight,
	C.XK_Page_Up: tty.KPgUp, C.XK_KP_Page_Up: tty.KPgUp,
	C.XK_Page_Down: tty.KPgDn, C.XK_KP_Page_Down: tty.KPgDn,
	C.XK_Home: tty.KHome, C.XK_KP_Home: tty.KHome,
	C.XK_End: tty.KEnd, C.XK_KP_End: tty.KEnd,
	C.XK_Delete: tty.KDel, C.XK_KP_Delete: tty.KDel,
	C.XK_F1: "F1", C.XK_F2: "F2", C.XK_F3: "F3", C.XK_F4: "F4",
	C.XK_F5: "F5", C.XK_F6: "F6", C.XK_F7: "F7", C.XK_F8: "F8",
	C.XK_F9: "F9", C.XK_F10: "F10", C.XK_F11: "F11", C.XK_F12: "F12",
}
