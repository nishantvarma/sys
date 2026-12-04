// plainKeys are the keys every editor has, the same in insert as in
// normal, so that a person who knows only a plain editor need not leave
// insert (`design/keys`): ctrl and a letter, delete, and the keys that
// move its caret, home and end, ctrl and an arrow a word, ctrl and home
// or end the text. shift and any motion is the motion growing the
// selection (grow), so the table names it once. ctrl-v is the view's,
// which makes it a paste.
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
