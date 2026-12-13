func (m *fm) bind() {
	m.keys = map[string]*binding{}
	b := func(key, desc string, act func()) {
		bd := &binding{key, desc, act}
		m.keys[key] = bd
		m.order = append(m.order, bd)
	}
	b("a", "copilot session", func() { m.detach(cmdAI) })
	b("b", "bookmark", m.bookmark)
	b("c", "copy", m.copy)
	b("d", "delete", m.rm)
	b("e", "edit", m.edit)
	b("f", "find by name", m.fzfind)
	b("F", "format", func() { m.spawn(true, true, "lint", "-f") })
	b("i", "add file", func() { m.create("touch", touch) })
	b(
		"I",
		"add dir",
		func() {
			m.create("mkdir", func(p string) error {
				return os.Mkdir(p, 0o755)
			})
		},
	)
	b("m", "open by memory", m.fzmemory)
	b("o", "open beside", func() { m.spawn(true, false, cmdOpen) })
	b("p", "paste", m.paste)
	b("q", "quit", m.quit)
	b("r", "rename", m.rename)
	b("s", "find by content", m.fzsearch)
	b("u", "drop the clip", func() { m.clip = nil })
	b("v", "version control", func() { m.spawn(false, false, cmdVC) })
	b("V", "git gui", func() { m.spawn(false, false, "gitk") })
	b("w", "wipe", func() { m.spawn(false, false, cmdWipe) })
	b("x", "cut", m.cut)
	b("Y", "yank content", m.yank)
	b("z", "zoxide", m.zoxide)
	// the keys that are not letters, in byte order, as sort puts them
	b(" ", "select", m.toggleSel)
	b("'", "mark here", func() {
		if m.alt != "" {
			m.alt = ""
		} else {
			m.alt = m.place()
		}
	})
	b("*", "chmod +x", m.chmod)
	b("+", "clone dir", func() { m.clone(true) })
	b(".", "hidden", func() { m.hidden = !m.hidden })
	b(";", "shell", func() { m.detach() })
	b("=", "clone", func() { m.clone(false) })
	b("?", "help", m.help)
	b("@", "link", m.link)
	b("`", "home", func() { m.cd(userHome) })
	// in and out: enter and right, which differ on a file (in), backspace
	// and left. the view also sends right and left for l and h, for a row
	// has no left or right of its own
	up := func() { m.cd(filepath.Dir(m.cwd)) }
	b(tty.KEnter, "", m.enter)
	b(tty.KRight, "in, or read the file", m.in)
	b(tty.KBack, "", up)
	b(tty.KLeft, "", up)
	b(tty.KTab, "", m.tab)
	for _, k := range []string{tty.KShiftUp, tty.KShiftLeft} {
		b(k, "earlier: swap numbers", func() { m.reorder(-1) })
	}
	for _, k := range []string{tty.KShiftDown, tty.KShiftRight} {
		b(k, "later: swap numbers", func() { m.reorder(1) })
	}
}
