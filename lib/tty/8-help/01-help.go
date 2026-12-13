// Help paints a titled key/description grid and waits for a key. Rows with
// an empty desc are dropped and " " shows as "space"; the grid is packed
// into as many columns as the terminal height needs, so a long keymap never
// scrolls off the top.
func Help(t *Term, title string, keys [][2]string) {
	defer t.forget() // the screen was the help's
	const bold, dim, yellow = "\x1b[1m", "\x1b[2m", "\x1b[33m"
	type cell struct{ key, desc string }
	var cs []cell
	keyw := 0
	for _, k := range keys {
		key, desc := Label(k[0]), k[1]
		if desc == "" {
			continue
		}
		keyw = max(keyw, len(key))
		cs = append(cs, cell{key, desc})
	}
	_, h := t.Size()
	rows := max(1, h-4) // title, a blank, a blank, "press any key"
	cols := (len(cs) + rows - 1) / rows
	rows = (len(cs) + cols - 1) / cols // balance a short last column
	colw := make([]int, cols)          // widest desc per column
	for i, c := range cs {
		colw[i/rows] = max(colw[i/rows], len([]rune(c.desc)))
	}
	t.Write(Clear + bold + title + Sgr0 + CRLF + CRLF)
	for r := range rows {
		for c := 0; c*rows+r < len(cs); c++ {
			x := cs[c*rows+r]
			t.Write(fmt.Sprintf("  %s%-*s%s %s", yellow, keyw,
				x.key, Sgr0, x.desc))
			if (c+1)*rows+r < len(cs) {
				pad := colw[c] - len([]rune(x.desc)) + 2
				t.Write(strings.Repeat(" ", pad))
			}
		}
		t.Write(CRLF)
	}
	t.Write(dim + CRLF + "  press any key" + Sgr0)
	t.Flush()
	t.ReadKey()
}
