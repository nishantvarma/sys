// bind makes the table of fm's acts, which keys and verbs are both read in.
func (m *fm) bind() {
	m.keys = map[string]*binding{}
	b := func(key, verb, desc string, act func()) {
		bd := &binding{key, verb, desc, act}
		m.keys[key] = bd
		m.order = append(m.order, bd)
	}
	b("a", "agent", "ai session", func() { m.detach("a") })
	b("b", "marks", "open a mark", m.marks)
	b("c", "select", "make the row this", m.selectRow)
	b("d", "diff", "diff", func() { m.look("diff", "d") })
	b("e", "edit", "edit", m.edit)
	b("f", "find", "find by name", m.fzfind)
	b("F", "format", "format", func() {
		m.spawn(true, true, "lint", "-f")
	})
	b("h", "history", "history", func() { m.look("history", "h") })
	b("i", "inspect", "what it is, and can do",
		func() { m.look("inspect", "i") })
	b("m", "mark", "mark", m.mark)
	b("o", "open", "open, or run a program",
		func() { m.spawn(true, false, "o") })
	b("p", "put", "put what is held here", m.paste)
	b("q", "quit", "quit", m.quit)
	b("r", "read", "read", func() { m.look("render", "r") })
	b("s", "search", "search by what is in them", m.fzsearch)
	b("t", "create", "create a file, or a folder: a/", m.create)
	b("u", "drop", "drop the clip", func() {
		m.clip, m.cutting = nil, false
	})
	b("V", "gitk", "git gui", func() { m.spawn(false, false, "gitk") })
	b("w", "wipe", "wipe", m.wipe)
	b("x", "cut", "cut; p moves it, or renames it here", m.cut)
	b("X", "remove", "remove", m.rm)
	b("y", "copy", "copy, its address too", m.copy)
	b("Y", "yank", "yank content", m.yank)
	b("z", "jump", "zoxide", m.zoxide)
	// the keys that are not letters, in byte order, as sort puts them
	b(" ", "choose", "choose, for these", m.toggleSel)
	b("'", "pin", "pin the row, for Tab", func() {
		if m.alt != "" {
			m.alt = ""
		} else {
			m.alt = m.place()
		}
	})
	b("*", "chmod", "chmod +x", m.chmod)
	b("+", "clone-folder", "clone dir", func() { m.clone(true) })
	b("-", "return", "back to where you were", func() { m.walk("-") })
	b(".", "hidden", "hidden", func() { m.hidden = !m.hidden })
	b(";", "shell", "shell", func() { m.detach() })
	b("=", "clone", "clone", func() { m.clone(false) })
	b("?", "help", "help", m.help)
	b("@", "link", "link", m.link)
	b("[", "previous", "previous of these", func() { m.walk("[") })
	b("]", "next", "next of these", func() { m.walk("]") })
	b("`", "home", "home", func() { m.cd(userHome) })
	// in and out: enter and right, which differ on a file (in), backspace
	// and left. the view also sends right for l, for a row has no right of
	// its own
	up := func() { m.cd(filepath.Dir(m.cwd)) }
	b(tty.KEnter, "enter", "into a folder, or open the file",
		m.enter)
	b(tty.KRight, "in", "in, or read the file", m.in)
	b(tty.KBack, "out", "", up)
	b(tty.KLeft, "out", "out, up a folder, as backspace", up)
	b(tty.KTab, "back", "to the pin, or the row before", m.tab)
	b(tty.KEsc, "clear", "choose none", m.clear)
	for _, k := range []string{tty.KShiftUp, tty.KShiftLeft} {
		b(k, "earlier", "earlier: swap numbers",
			func() { m.reorder(-1) })
	}
	for _, k := range []string{tty.KShiftDown, tty.KShiftRight} {
		b(k, "later", "later: swap numbers",
			func() { m.reorder(1) })
	}
}
