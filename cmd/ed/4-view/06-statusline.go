// statusLine is the bottom line: the mode, the file with the rest of ed's
// state (draw), + while unsaved say, or a passing message instead; and at the
// right edit, its name, where a lens says its own, then line:col and how far
// down the text the line is, where they fit, the name the first to go. It is
// never wider than w, for the last row would scroll.
func statusLine(
	n *outline.Node,
	state []string,
	status string,
	line, col, w int,
) string {
	mode := state[0]
	info, fg := outline.Tilde(n.Text), palette.Soft
	if len(state) > 1 {
		info += " " + strings.Join(state[1:], " ")
	}
	if status != "" {
		info, fg = status, palette.Fore
	}
	right := fmt.Sprintf("%d:%d %d%% ", line+1, col+1,
		(line+1)*100/len(n.Kids))
	word := fit(" "+mode, w)
	name := "edit  "
	if tty.Width(word+"  "+info+name+right) >= w {
		name = ""
	}
	if tty.Width(word+"  "+right) > w {
		right = ""
	}
	info = fit("  "+info, w-tty.Width(word+name+right)-1)
	used := tty.Width(word + info + name + right)
	return tty.Paint(word, modeColour(mode), palette.Ground, true) +
		tty.Paint(info, fg, palette.Ground, false) +
		blank(w-used) + tty.Paint(name, palette.Faint, palette.Ground,
		false) + tty.Paint(right, palette.Soft, palette.Ground,
		false)
}
