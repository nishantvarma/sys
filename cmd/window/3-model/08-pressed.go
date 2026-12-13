// pressed takes a key named as tty names it. While a line is asked (ask), the
// key edits the answer: return gives it, and esc or ctrl-c gives up, as on the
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
	case a.asking && name == tty.KEnter:
		a.asking = false
		a.told(a.answer, true)
	case a.asking && (name == tty.KEsc || name == tty.KInt):
		a.asking = false
		a.told("", false)
	case a.asking:
		a.edit(k)
	case a.isText(), a.one:
		a.key(outline.Key{Name: name})
	case a.v.Asks(k) != "":
		a.ask(a.v.Asks(k), "", func(text string, _ bool) {
			if ev, theirs := a.v.Handle(tty.Key{Name: k.Token(),
				Text: text}); theirs {
				a.key(ev)
			}
		})
	default:
		if ev, theirs := a.v.Handle(k); theirs {
			a.key(ev)
		}
	}
}
