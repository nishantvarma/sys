// source is a text's pane as ed draws it on the terminal: the lines, scrolled
// to keep the cursor in sight, and the status line at the bottom.
func (p *pane) source() []*strip {
	if p.tree == nil || len(p.rows) == 0 {
		return nil
	}
	body := max(1, p.high-1)
	p.first = max(0, min(p.first, p.cur))
	if p.cur >= p.first+body {
		p.first = p.cur - body + 1
	}
	col := p.column(p.cur)
	wide := max(1, p.cols-gutter)
	p.off = max(0, min(p.off, col))
	if col >= p.off+wide {
		p.off = col - wide + 1
	}
	var lines []*strip
	for i := p.first; i < p.first+body; i++ {
		if i < len(p.rows) {
			lines = append(lines, p.line(i))
		} else {
			lines = append(lines, &strip{})
		}
	}
	mode := ""
	if len(p.state) > 0 {
		mode = p.state[0]
	}
	colours := map[string]string{"insert": palette.Plus,
		"extend": palette.Link}
	colour := colours[mode]
	if colour == "" {
		colour = palette.Accent
	}
	info, fg := p.tree.Text, palette.Soft
	if short := home(info); short != info {
		info = "~/" + short
	}
	if len(p.state) > 1 {
		info += " " + strings.Join(p.state[1:], " ")
	}
	if p.status != "" {
		info, fg = p.status, palette.Fore
	}
	foot := (&strip{}).add(" "+mode, colour, "", true).
		add("  "+info, fg, "", false)
	at := fmt.Sprintf("%d:%d %d%%", p.cur+1, p.runeAt(p.cur)+1,
		(p.cur+1)*100/len(p.rows))
	name := "edit  "
	if foot.w+len(name+at) >= p.cols {
		name = "" // the first to go
	}
	right := (&strip{}).add(name, palette.Faint, "", false).
		add(at, palette.Soft, "", false)
	return append(lines, foot.right(right, p.cols))
}
