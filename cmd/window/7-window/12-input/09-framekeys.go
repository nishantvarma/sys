// frameKeys are the frame's keys, in fm's order: those under the prefix, the
// letters first and the rest by byte, then those without it, by name.
var frameKeys = []binding{
	{"` c", "a new terminal", turns("new")},
	{"` k", "clear the terminal", inPanel((*window).clear)},
	{"` o", "the next pane", func(v *window) { v.s.focus(v.s.eye + 1) }},
	{"` t", "hide or show the panel",
		func(v *window) { v.s.hide(!v.s.hidden) }},
	{"` x", "close the terminal", inPanel(turns("close"))},
	{"` !", "the tab alone, the others out of sight", turns("only")},
	{"` \"", "a new terminal, under", turns("stack")},
	{"` %", "a new terminal, beside", turns("split")},
	{"` ,", "a label for the terminal", inPanel(func(v *window) {
		v.s.order[v.s.eye].relabel()
	})},
	{"` 1 to 9", "that terminal", nil},
	{"` ;", "the pane before", func(v *window) { v.s.focusOn(v.was) }},
	{"` ?", "these keys", func(v *window) { v.help = true }},
	{"` [", "all the terminal said, in ed", inPanel((*window).said)},
	{"` `", "a backtick", nil},
	{"` arrows", "the pane that way", nil},
	{"` tab", "the terminal before", nil},
	{"ctrl-shift-c", "copy what a drag marked in a terminal", nil},
	{"ctrl-shift-v", "paste into a terminal", nil},
	{"f1", "the slot alone, or the frame again",
		func(v *window) { v.s.zoomed = !v.s.zoomed }},
	{"f11", "full screen, or the window again",
		func(v *window) { v.w.Full() }},
	{"f12", "hide or show the panel",
		func(v *window) { v.s.hide(!v.s.hidden) }},
	{"shift-home end", "a terminal's first row, or live again", nil},
	{"shift-pgup pgdn", "a page back in a terminal, or on", nil},
}
