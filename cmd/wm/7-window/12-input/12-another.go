// another is a key that puts a new terminal in the group with the eye, beside
// or under all that this shows, op between them, and gives it the eye.
func another(op string) func(*window) {
	return func(v *window) {
		r, _ := v.s.edit(func(d *desk.Desk) (desk.Run, error) {
			return d.Beside(v.s.eye.run, op)
		})
		v.s.front(v.s.on(r))
	}
}
