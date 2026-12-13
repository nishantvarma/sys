// moveTo is a move of the view's own to row id: the cursor goes there at once,
// before the program hears it, its way kept from the row it left (behind).
func (v *Term) moveTo(id string) {
	if c := v.cursor(v.rows()); len(v.moved) == 0 && c != nil {
		v.moved = []string{c.ID}
	}
	v.cur, v.moved = id, append(v.moved, id)
}
