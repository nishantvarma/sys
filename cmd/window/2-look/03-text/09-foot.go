// foot is a text's status line as ed draws it on the terminal
// (`cmd/ed/4-view/06-statusline.go`): the mode, the file with the rest of ed's
// state, or a passing message instead, and at the right, where they fit, ed's
// name, the cursor's line and column, and how far down the text the line is.
func (p *pane) foot() *strip {
	colour := palette.Accent
	switch p.mode() {
	case "insert":
		colour = palette.Plus
	case "extend":
		colour = palette.Link
	}
	info, fg := outline.Tilde(p.tree.Text), palette.Soft
	if len(p.state) > 1 {
		info += " " + strings.Join(p.state[1:], " ")
	}
	if p.status != "" {
		info, fg = p.status, palette.Fore
	}
	k := (&strip{}).add(" "+p.mode(), colour, "", true).
		add("  "+info, fg, "", false)
	at := fmt.Sprintf("%d:%d %d%%", p.cur+1, p.runeAt(p.cur)+1,
		(p.cur+1)*100/len(p.rows))
	name := "edit  "
	if k.w+len(name+at) >= p.cols {
		name = "" // the first to go
	}
	right := (&strip{}).add(name, palette.Faint, "", false).
		add(at, palette.Soft, "", false)
	return k.right(right, p.cols)
}
