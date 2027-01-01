func (t *setter) code(n *tree.Node, in int) {
	ls := strings.Split(n.Text, NL)
	wide := 0
	for _, l := range ls {
		wide = max(wide, tty.Width(printable(l)))
	}
	for _, l := range ls {
		k := t.start(in)
		k.add(" "+printable(l), look.Fore, look.Panel, false)
		k.pad(in+wide+2, look.Panel)
		t.end(k, n.ID)
	}
}
