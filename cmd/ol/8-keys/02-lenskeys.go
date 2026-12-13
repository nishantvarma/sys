// lensKeys are every lens's keys, in fm's order, the letters, then the rest.
// It is a func, not a var, as ed's normalKeys is: help reads the table and the
// table names help, which as vars would be an init cycle.
func lensKeys() []binding {
	return []binding{
		{"e", "edit the row's line, in ed", (*lensing).edit},
		{"q", "back to fm, or quit outside a frame", (*lensing).quit},
		{"?", "help", (*lensing).help},
		{tty.KEsc, "back to fm, in a frame", (*lensing).escape},
		{tty.KEnter, "open what the row names, a commit's with" +
			" git show", (*lensing).open},
		{tty.KTab, "the lens before, or with none the next",
			(*lensing).turn},
		{tty.KLeft, "", (*lensing).out},
	}
}
