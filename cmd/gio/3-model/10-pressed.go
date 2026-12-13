// pressed takes a key named as tty names it. While a prompt is asked, the key
// edits the answer: return answers, and esc or ctrl-c gives up, as on the
// terminal. On a text, or where a key is asked for (one), it goes to the
// program; on anything else the view gets it first, and hands on what is not
// its own. A key the view asks a line for (view.Asks), as / does, asks it
// here, since in the window the view has no terminal to ask on, and the answer
// goes to the view with the key.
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
		if a.asks == "" {
			a.send("answer",
				object{"text": text, "ok": name == tty.KEnter})
		} else if ev, theirs := a.v.Handle(tty.Key{Name: a.asks,
			Text: text}); theirs {
			a.send("key", ev)
		}
		a.asks = ""
	case a.asking:
		a.edit(k)
	case a.isText(), a.one:
		a.key(name, "")
	case a.v.Asks(k) != "":
		a.asking, a.asks = true, k.Token()
		a.prompt, a.answer, a.at = a.v.Asks(k), "", 0
	default:
		if ev, theirs := a.v.Handle(k); theirs {
			a.send("key", ev)
		}
	}
}
