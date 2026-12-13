// say puts run r on a row in fg, or, when it is an address, as an underlined
// link (words).
func say(k *ink, r *outline.Node, fg, bg string, bold bool) {
	if r.Kind != "addr" {
		k.add(printable(r.Text), fg, bg, bold)
		return
	}
	k.add(printable(r.Text), palette.Link, bg, bold).under()
	k.runs[len(k.runs)-1].To = r.To
}
