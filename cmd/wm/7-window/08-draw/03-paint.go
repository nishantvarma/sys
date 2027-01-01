// paint draws the ground, the groups on it, and in the last row the desk's own
// tag, or a line that is asked there, or what is wrong with the text, till it
// is mended, or which window did not close. Nothing is seen of these while a
// tab has the whole screen, but what is asked or said. It notes where that
// leaves each program's slot, from the ground up: its place, as what runs
// there is drawn (program), and then what is drawn over it (cover).
func (v *window) paint() {
	ground(v.pic)
	v.slots = map[int]win.Slot{}
	for _, p := range v.s.programs {
		v.slots[p.slot] = win.Slot{}
	}
	for _, o := range v.s.others {
		v.slots[o.Slot] = win.Slot{}
	}
	v.tabs(v.pic, v.s.screen)
	k, row := &strip{}, v.pic.Rect
	row.Min.Y = (v.s.h - 1) * cellH
	v.off = image.Point{} // what the hand has is drawn by now
	if v.s.whole {
		v.cover(v.pic, v.pic.Rect, look.Back)
		v.program(v.pic, v.s.eye)
	}
	v.dialogs()
	delete(v.slots, 0) // the views', which have none
	switch {
	case v.bottom != nil:
		k = v.bottom.asked()
	case v.s.wrong != nil:
		k.add(" "+v.s.wrong.Error(), "", "", false)
	case v.s.notice != "":
		k.add(" "+v.s.notice, "", "", false)
	case v.s.whole:
		return
	default:
		v.cover(v.pic, row, look.Back)
		v.names(v.pic, v.s.screen)
		return
	}
	v.cover(v.pic, row, look.Back)
	v.row(v.pic, v.bottom, k.pad(v.s.w, ""), row.Min)
}
