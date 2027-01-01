// lensKeys are every lens's keys, in fm's order, the letters, then the rest.
// It is a func, not a var, as ed's normalKeys is: help reads the table and the
// table names help, which as vars would be an init cycle.
func lensKeys() []binding {
	return []binding{
		{"c", "select", "make the row this", (*lensing).selectRow},
		{"d", "diff", "the row's diff", look("diff")},
		{"e", "edit", "edit the row's line, in ed", (*lensing).edit},
		{"h", "hist", "the row's history", look("hist")},
		{"i", "info", "what the row is, and can do", look("info")},
		{"m", "mark", "mark the row", (*lensing).mark},
		{"o", "open", "", (*lensing).open},
		{"q", "quit", "back to fm, or quit",
			(*lensing).quit},
		{"r", "read", "the row's parts", look("read")},
		{"y", "copy", "copy the row's address", (*lensing).copy},
		{"!", "run", "run the row, if it is a program",
			(*lensing).launch},
		{"]", "next", "the next of these", walk("]")},
		{"[", "previous", "the one before", walk("[")},
		{"-", "return", "back to where you were", walk("-")},
		{"?", "help", "help", (*lensing).help},
		{tty.KEsc, "out", "back to fm", (*lensing).out},
		{tty.KEnter, "open", "open what the row names, a" +
			" commit's with git show", (*lensing).open},
		{tty.KTab, "back", "the lens before, or with none the next",
			(*lensing).turn},
		{tty.KLeft, "out", "", (*lensing).out},
		{tty.KRight, "in", "", (*lensing).in},
	}
}
