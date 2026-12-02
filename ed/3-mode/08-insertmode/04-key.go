// key types k at the caret. Insert is a plain editor's: its keys work here
// as in normal (plainKeys), shift growing a selection, and a selection, as
// shift or a drag leaves one, is typed over, what writes taking it away
// first, and backspace taking only it; with ctrl, backspace and delete take
// a word. An arrow across one, with no shift, puts the caret at its end on
// the arrow's side.
func (insertMode) key(e *editor, k tty.Key) {
	e.armed = false
	if e.grow(k) {
		return
	}
	if act, ok := plainMap[k.Token()]; ok {
		if act != nil {
			act(e)
		}
		return
	}
	writes := k.Name == tty.KEnter || k.Name == tty.KBack ||
		k.Name == tty.KTab || k.Name == "" && unicode.IsPrint(k.Rune)
	if writes {
		e.pay()
	}
	if a, c := e.rng(); e.caret.anchor != e.caret.head && writes {
		e.b.cut(a, c)
		e.place(a)
		if k.Name == tty.KBack {
			return
		}
	}
	lo, hi := order(e.caret.anchor, e.caret.head)
	across := lo != hi && !e.ext
	switch {
	case k.Name == tty.KEsc:
		e.leaveInsert()
	case k.Name == tty.KEnter:
		e.place(e.b.split(e.head()))
	case k.Name == tty.KBack:
		e.place(e.b.backspace(e.head()))
	case k.Name == tty.KTab:
		e.place(e.b.insert(e.head(), '\t'))
	case k.Name == "C-"+tty.KBack:
		e.deleteWord(true)
	case k.Name == "C-"+tty.KDel:
		e.deleteWord(false)
	case k.Name == tty.KLeft && across:
		e.place(lo)
	case k.Name == tty.KRight && across:
		e.place(hi)
	case k.Name == tty.KLeft:
		e.left()
	case k.Name == tty.KRight:
		e.right()
	case k.Name == tty.KUp:
		e.up()
	case k.Name == tty.KDown:
		e.down()
	case k.Name == tty.KPgUp:
		e.page(-1)
	case k.Name == tty.KPgDn:
		e.page(1)
	case writes:
		e.place(e.b.insert(e.head(), k.Rune))
	}
}
