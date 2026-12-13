var scrolls = []binding{
	{"g", "top", "", scroll(-1<<30, 0)},
	{"G", "bottom", "", scroll(1<<30, 0)},
	{"j", "down a line", "", scroll(1, 0)},
	{"k", "up a line", "", scroll(-1, 0)},
	{tty.KPgUp, "page up", "", scroll(0, -1)},
	{tty.KPgDn, "page down", "", scroll(0, 1)},
}
