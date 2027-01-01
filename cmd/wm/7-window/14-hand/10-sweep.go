// sweep is a drag that makes a group, from where it began to where it is: by
// the left button one of this, or of the desk's folder where there is none,
// and by the right one a terminal.
func (v *window) sweep(h *hand, down int) act {
	return func(d *desk.Desk) (desk.Run, error) {
		name, address := "", ""
		if down == 1 {
			cur := state.Read(state.Path("cur", "none"))
			address = cmp.Or(cur, v.s.dir)
			name = filepath.Base(address)
		}
		a, b := v.letters(h.from), v.letters(v.at)
		to := image.Rectangle{Min: a, Max: b}.Canon()
		at := desk.Place{X: to.Min.X, Y: to.Min.Y, W: to.Dx(),
			H: to.Dy()}
		at = at.Within(v.s.desk.Room)
		r := d.New(name, address, &at)
		v.s.raise(r)
		return r, nil
	}
}
