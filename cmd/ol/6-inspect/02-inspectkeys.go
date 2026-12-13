// inspectKeys are the inspect lens's own: enter and o run the verb of its row,
// and so does the letter a row shows, where it is no key of every lens.
var inspectKeys = []binding{
	{tty.KEnter, "open", "run the verb the row names; else open" +
		" what it names", pick},
	{"o", "open", "", pick},
	{"p", "put", "", pickRow("p")},
	{"x", "move", "", pickRow("x")},
	{"X", "remove", "", pickRow("X")},
}
