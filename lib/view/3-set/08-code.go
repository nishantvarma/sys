func (t *setter) code(n *outline.Node, in int) {
	ls := strings.Split(n.Text, "\n")
	wide := 0
	for _, l := range ls {
		wide = max(wide, tty.Width(printable(l)))
	}
	for _, l := range ls {
		k := t.start(in)
		k.add(" "+printable(l), palette.Fore, palette.Panel, false)
		k.pad(in+wide+2, palette.Panel)
		t.end(k, n.ID)
	}
}
