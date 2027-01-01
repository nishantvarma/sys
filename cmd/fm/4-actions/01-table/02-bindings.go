// bindings are fm's acts, which keys and verbs are both found in (bound): the
// letters, then the other keys in byte order, as sort puts them, then those
// with names. It is a func, not a var, as ed's normalKeys is: help reads the
// table and the table names help, which as vars would be an init cycle.
func bindings() []binding {
	earlier := func(m *fm) { m.reorder(-1) }
	later := func(m *fm) { m.reorder(1) }
	return []binding{
		{"a", "agent", "ai session", func(m *fm) { m.detach("a") }},
		{"b", "marks", "your marks, in read", (*fm).marks},
		{"c", "select", "make the row this", (*fm).selectRow},
		{"d", "diff", "diff", look("diff", "d")},
		{"e", "edit", "edit", (*fm).edit},
		{"f", "find", "find by name", (*fm).find},
		{"F", "format", "format", func(m *fm) {
			m.spawn(true, "lint", "-f", m.cur())
		}},
		{"h", "hist", "history", look("hist", "h")},
		{"i", "info", "what it is, and can do", look("info", "i")},
		{"m", "mark", "mark", (*fm).mark},
		{"o", "open", "open", (*fm).open},
		{"p", "put", "put what is held here", (*fm).paste},
		{"q", "quit", "quit", (*fm).quit},
		{tty.KInt, "quit", "", (*fm).quit},
		{"r", "read", "read", look("read", "r")},
		{"s", "search", "search by what is in them", (*fm).search},
		{"t", "create", "create a file, or a folder: a/",
			(*fm).create},
		{"u", "drop", "drop the clip", func(m *fm) {
			m.clip, m.cutting = nil, false
		}},
		{"V", "gitk", "git gui", func(m *fm) {
			m.spawn(false, "gitk")
		}},
		{"w", "wipe", "wipe", (*fm).wipe},
		{"x", "cut", "cut; p moves it, or renames it here",
			(*fm).cut},
		{"X", "remove", "remove", (*fm).remove},
		{"y", "copy", "copy, its address too", (*fm).copy},
		{"Y", "yank", "yank content", (*fm).yank},
		{"z", "jump", "zoxide", (*fm).jump},
		{" ", "choose", "choose, for these", (*fm).choose},
		{"!", "run", "run, if it is a program", (*fm).launch},
		{"'", "pin", "pin the row, for Tab", (*fm).pin},
		{"*", "chmod", "chmod +x", (*fm).chmod},
		{"+", "clone-folder", "clone folder", func(m *fm) {
			m.clone(true)
		}},
		{"-", "return", "back to where you were", walk("-")},
		{".", "hidden", "hidden", func(m *fm) {
			m.hidden = !m.hidden
		}},
		{";", "shell", "shell", func(m *fm) { m.detach() }},
		{"=", "clone", "clone", func(m *fm) { m.clone(false) }},
		{"?", "help", "help", (*fm).help},
		{"@", "link", "link", (*fm).link},
		{"[", "previous", "previous of these", walk("[")},
		{"]", "next", "next of these", walk("]")},
		{"`", "home", "home", func(m *fm) { m.cd(userHome) }},
		// in and out: enter and right, which differ on a file (in),
		// backspace and left. the view also sends right for l, for a
		// row has no right of its own
		{tty.KEnter, "enter", "into a folder, or open the file",
			(*fm).enter},
		{tty.KRight, "in", "in, or read the file", (*fm).in},
		{tty.KBack, "out", "", (*fm).out},
		{tty.KLeft, "out", "out, up a folder, as backspace",
			(*fm).out},
		{tty.KTab, "back", "to the pin, or the row before",
			(*fm).back},
		{tty.KEsc, "clear", "choose none", (*fm).clear},
		{tty.KShiftUp, "earlier", "earlier: swap numbers", earlier},
		{tty.KShiftLeft, "earlier", "earlier: swap numbers", earlier},
		{tty.KShiftDown, "later", "later: swap numbers", later},
		{tty.KShiftRight, "later", "later: swap numbers", later},
	}
}
