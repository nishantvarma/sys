// gives notes which window has the keys of a slot, or none, before that is
// news, and where the slot has the keys, X's focus goes along.
func (x *window) gives(slot, to C.Window) {
	x.keys.Lock()
	defer x.keys.Unlock()
	was := x.takes[slot]
	if x.takes[slot] = to; to == C.None {
		delete(x.takes, slot)
	}
	if was != to && x.has == slot {
		x.focus()
	}
}
