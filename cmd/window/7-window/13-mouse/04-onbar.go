// onBar takes a press of button down off every pane. A left one on a slot's
// bar turns the slot's tabs by the word under it (turned), but on ⛶ it is f1
// (bound); a middle one closes the tab there, as a browser's.
func (v *window) onBar(down int, at image.Point) {
	slot, name := v.chip(at)
	act := bound(name)
	switch {
	case name == "":
	case down == 1 && act != nil:
		act(v)
	case down == 1:
		v.turned(slot, name)
	case down == 2 && act == nil:
		v.turned(slot, "close", name)
	}
}
