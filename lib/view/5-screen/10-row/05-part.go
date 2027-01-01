// part draws a part on a row by its kind, a declaration's name bold as in a
// man page. An address in any is a link (runOf).
func (v *Term) part(k *ink, n *tree.Node, bg string, on bool) {
	text := name(n)
	switch n.Kind {
	case "title":
		k.add(text, look.Fore, bg, true)
	case "row":
		k.add(text, look.Fore, bg, on)
		k.pad(k.w+column(v.up[n].Kids)-tty.Width(text), bg)
		if l := lead(n); l != nil {
			k.add("  "+printable(l.Text), look.Soft, bg, false)
		}
	case "item", "step":
		s, c := sign(n)
		k.add(s, c, bg, false)
		for _, r := range told(n) {
			k.put(runOf(r, look.Fore, bg,
				on || r.Kind == "strong"))
		}
	case "code":
		more := ""
		if strings.Contains(n.Text, NL) {
			more = " …"
		}
		k.add(" "+text+more+" ", look.Fore, look.Panel, false)
	case "para":
		for _, r := range told(n) {
			k.put(runOf(r, look.Soft, bg, false))
		}
	default:
		l, head := look.Of(n.Kind), n.Kind == "section"
		runs := n.Runs
		if len(runs) == 0 {
			runs = []*tree.Node{{Text: text}}
		}
		for _, r := range runs {
			k.put(runOf(r, l.Color, bg,
				on || head || r.Kind == "name"))
		}
		k.add(l.Mark, look.Faint, bg, false)
	}
}
