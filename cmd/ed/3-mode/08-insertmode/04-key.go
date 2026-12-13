// key types k at the caret, as a plain editor does. A key that writes
// deletes the selection first, so backspace takes only it. An arrow
// without shift puts the caret at the selection's end on the arrow's side.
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
