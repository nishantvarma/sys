// plainKeys are the keys every plain editor has, the same in insert as in
// normal (`doc/design/keys.md`). Shift with any motion grows the selection
// (grow). ctrl-v is the view's, which turns it into a paste.
func plainKeys() []binding {
	return []binding{
		{tty.KInt, "copy +clipboard", (*editor).copySel},
		{"C-x", "cut +clipboard", (*editor).cutSel},
		{"C-v", "paste the clipboard", nil},
		{"C-z", "undo", (*editor).undo},
		{"C-y", "redo", (*editor).redo},
		{"C-s", "save", (*editor).doSave},
		{"C-a", "select all", (*editor).selectAll},
		{tty.KDel, "delete forward", (*editor).deleteFwd},
		{tty.KHome, "line start", (*editor).toStart},
		{tty.KEnd, "line end", (*editor).toEnd},
		{"C-" + tty.KLeft, "word back", (*editor).wordLeft},
		{"C-" + tty.KRight, "next word", (*editor).wordRight},
		{"C-" + tty.KHome, "text start", (*editor).toTop},
		{"C-" + tty.KEnd, "text end", (*editor).toLast},
		{"S-", "and a motion: grow", nil},
	}
}
