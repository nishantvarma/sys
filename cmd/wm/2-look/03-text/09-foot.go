// foot is a text's status line as ed draws it on the terminal
// (`cmd/ed/4-view/06-statusline.go`): the mode, the file with the rest of ed's
// state, or a passing message instead, and at the right, where they fit, ed's
// name, the cursor's line and column, and how far down the text the line is.
func (p *program) foot() *strip {
	colour := look.Accent
	switch p.mode() {
	case "insert":
		colour = look.Plus
	case "extend":
		colour = look.Link
	}
	info, fg := tree.Tilde(p.tree.Text), look.Soft
	if len(p.state) > 1 {
		info += " " + strings.Join(p.state[1:], " ")
	}
	if p.status != "" {
		info, fg = p.status, look.Fore
	}
	k := (&strip{}).add(" "+p.mode(), colour, "", true).
		add("  "+info, fg, "", false)
	at := fmt.Sprintf("%d:%d %d%%", p.cur+1, p.runeAt(p.cur)+1,
		(p.cur+1)*100/len(p.rows))
	name := "edit  "
	if k.w+len(name+at) >= p.cols {
		name = "" // the first to go
	}
	right := (&strip{}).add(name, look.Faint, "", false).
		add(at, look.Soft, "", false)
	return k.right(right, p.cols)
}
