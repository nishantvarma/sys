// infoKeys are the info lens's own: enter and o run the verb of its row,
// and so does the letter a row shows, where it is no key of every lens; y is
// one, but called here what it gives.
var infoKeys = []binding{
	{tty.KEnter, "open", "run the verb the row names; else open" +
		" what it names", pick},
	{"o", "open", "", pick},
	{"p", "put", given["p"] + ", at the prompt", pickRow("p")},
	{"x", "move", "", pickRow("x")},
	{"X", "remove", "", pickRow("X")},
	{"y", "copy", given["y"] + ", on the clipboard",
		(*lensing).copy},
}
