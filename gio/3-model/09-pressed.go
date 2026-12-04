// pressed is a key named as tty names it: a prompt's while one is asked,
// return answering it, esc and ctrl-c giving it up, as on the terminal; a
// text's program's; else the view's first
func (a *app) pressed(name string) {
	k := tty.Key{Name: name}
	if r := []rune(name); len(r) == 1 {
		k = tty.Key{Rune: r[0]}
	}
	switch {
	case name == "":
	case a.asking && (name == tty.KEnter || name == tty.KEsc ||
		name == tty.KInt):
		a.asking = false
		text := a.answer
		if name != tty.KEnter {
			text = ""
		}
		a.send("answer",
			object{"text": text, "ok": name == tty.KEnter})
	case a.asking:
		a.edit(k)
	case a.isText():
		a.key(name, "")
	default:
		if ev, theirs := a.v.Handle(k); theirs {
			a.send("key", ev)
		}
	}
}
