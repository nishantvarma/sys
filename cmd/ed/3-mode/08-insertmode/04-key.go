// key types k at the caret, as a plain editor does. An arrow without shift
// puts the caret at the selection's end on the arrow's side.
func (insertMode) key(e *editor, k tty.Key) {
	if e.grow(k) {
		return
	}
	if act, ok := plainMap[k.Token()]; ok {
		if act != nil {
			act(e)
		}
		return
	}
	lo, hi := order(e.caret.anchor, e.caret.head)
	across := lo != hi && !e.ext
	switch k.Name {
	case "":
		if !unicode.IsControl(k.Rune) {
			e.write(k.Rune)
		}
	case tty.KEnter:
		e.write('\n')
	case tty.KTab:
		e.write('\t')
	case tty.KBack:
		e.deleteTo(back)
	case "C-" + tty.KBack:
		e.deleteTo(wordBefore)
	case "C-" + tty.KDel:
		e.deleteTo(wordAfter)
	case tty.KLeft:
		if across {
			e.place(lo)
		} else {
			e.left()
		}
	case tty.KRight:
		if across {
			e.place(hi)
		} else {
			e.right()
		}
	case tty.KUp:
		e.up()
	case tty.KDown:
		e.down()
	case tty.KPgUp:
		e.pageUp()
	case tty.KPgDn:
		e.pageDown()
	case tty.KEsc:
		e.leaveInsert()
	}
}
