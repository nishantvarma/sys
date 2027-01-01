// windowKeys are the window's own keys, in fm's order: those under the prefix,
// the letters first and the rest by byte, then those without it, by name. Most
// are a word of fr's (say). It is a func, as fm's bindings are, for keys reads
// the table that names it.
func windowKeys() []binding {
	return []binding{
		{"` c", "a new terminal", func(v *window) {
			if r, err := v.s.add("", v.s.eye.run); err == nil {
				v.s.word("go", "", r)
			}
		}},
		{"` e", "all the terminal said, in ed", func(v *window) {
			if p := v.s.last(false); p != nil {
				v.s.run("", v.s.dir, "e", "%"+p.run.Path())
			}
		}},
		{"` g", "a new group", func(v *window) {
			name := filepath.Base(v.s.folder(v.s.eye))
			v.asks("", "", v.s.screen.Free(name))
		}},
		{"` k", "clear the terminal", func(v *window) {
			if p := v.s.last(false); p != nil {
				p.mark = nil
				p.term.Clear()
			}
		}},
		{"` n", "the next drag sweeps a group of this, or by the " +
			"right button a terminal",
			func(v *window) { v.sweeps = true }},
		{"` o", "the next tab that shows",
			func(v *window) { v.s.next() }},
		{"` t", "put the terminals away, or back",
			say("away", "$SHELL*")},
		{"` x", "close the terminal, or else the group", say("close")},
		{"` !", "the tab alone in its group, if its shape has no +",
			say("show")},
		{"` \"", "a new terminal, under", another(" / ")},
		{"` %", "a new terminal, beside", another(" | ")},
		{"` ,", "the tab's line, to change, or else the group's",
			func(v *window) {
				on := v.s.lined()
				v.asks(on.Run.Path(), "", on.Line.String())
			}},
		{"` 1 to 9", "that terminal", nil}, // bound
		{"` ?", "these keys", say("press", "%keys")},
		{"` [", "the tab before, in this group", turn(-1)},
		{"` ]", "the next tab in this group", turn(1)},
		{"` `", "a backtick", nil}, // letter
		{"` down", "the tab below", toward(0, 1)},
		{"` left", "the tab at the left", toward(-1, 0)},
		{"` right", "the tab at the right", toward(1, 0)},
		{"` space", "every group loose, or back in the shape",
			say("loose", "*")},
		{"` tab", "the group before", say("go", "-")},
		{"` up", "the tab above", toward(0, -1)},
		{"ctrl-shift-c", "copy what a drag marked in a terminal", nil},
		{"ctrl-shift-v", "paste into a terminal", nil},
		{"f1", "the group in the whole room, or back", say("full")},
		{"f11", "full screen, or the window again",
			func(v *window) {
				if v.s.manages {
					v.s.whole = !v.s.whole
				} else {
					v.w.Full()
				}
			}},
		{"f12", "put the terminals away, or back",
			say("away", "$SHELL*")},
		{"shift-home end", "a terminal's first row, or live again",
			nil},
		{"shift-pgup pgdn", "a page back in a terminal, or on", nil},
	}
}
